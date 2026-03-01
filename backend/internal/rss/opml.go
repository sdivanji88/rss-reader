package rss

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
)

type OPMLFeedEntry struct {
	URL        string
	Title      string
	FolderPath []string
}

type OPMLInvalidEntry struct {
	URL    string
	Title  string
	Reason string
}

type opmlDocument struct {
	XMLName xml.Name `xml:"opml"`
	Body    opmlBody `xml:"body"`
}

type opmlBody struct {
	Outlines []opmlOutline `xml:"outline"`
}

type opmlOutline struct {
	Text     string        `xml:"text,attr"`
	Title    string        `xml:"title,attr"`
	Type     string        `xml:"type,attr"`
	XMLURL   string        `xml:"xmlUrl,attr"`
	Outlines []opmlOutline `xml:"outline"`
}

// ParseOPML extracts feed entries and per-entry validation errors.
func ParseOPML(data []byte) ([]OPMLFeedEntry, []OPMLInvalidEntry, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil, fmt.Errorf("empty file")
	}

	var doc opmlDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, nil, fmt.Errorf("invalid OPML XML: %w", err)
	}
	if strings.ToLower(doc.XMLName.Local) != "opml" {
		return nil, nil, fmt.Errorf("invalid OPML: root element must be <opml>")
	}
	if len(doc.Body.Outlines) == 0 {
		return nil, nil, fmt.Errorf("invalid OPML: missing outlines")
	}

	entries := make([]OPMLFeedEntry, 0, 32)
	invalid := make([]OPMLInvalidEntry, 0)
	for _, outline := range doc.Body.Outlines {
		collectOPMLEntries(outline, nil, &entries, &invalid)
	}

	if len(entries) == 0 && len(invalid) == 0 {
		return nil, nil, fmt.Errorf("invalid OPML: no feed entries found")
	}

	return entries, invalid, nil
}

func collectOPMLEntries(
	outline opmlOutline,
	path []string,
	entries *[]OPMLFeedEntry,
	invalid *[]OPMLInvalidEntry,
) {
	label := strings.TrimSpace(firstNonEmpty(outline.Title, outline.Text))
	xmlURL := strings.TrimSpace(outline.XMLURL)

	if xmlURL != "" {
		if err := validateFeedURL(xmlURL); err != nil {
			*invalid = append(*invalid, OPMLInvalidEntry{
				URL:    xmlURL,
				Title:  label,
				Reason: err.Error(),
			})
		} else {
			*entries = append(*entries, OPMLFeedEntry{
				URL:        xmlURL,
				Title:      label,
				FolderPath: append([]string(nil), path...),
			})
		}
	}

	childPath := path
	if xmlURL == "" && label != "" {
		childPath = append(append([]string(nil), path...), label)
	}

	for _, child := range outline.Outlines {
		collectOPMLEntries(child, childPath, entries, invalid)
	}

	if xmlURL == "" && len(outline.Outlines) == 0 && strings.EqualFold(strings.TrimSpace(outline.Type), "rss") {
		*invalid = append(*invalid, OPMLInvalidEntry{
			Title:  label,
			Reason: "missing xmlUrl attribute",
		})
	}
}

func validateFeedURL(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("invalid feed URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("feed URL must use http or https")
	}
	if u.Host == "" {
		return fmt.Errorf("feed URL host is required")
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
