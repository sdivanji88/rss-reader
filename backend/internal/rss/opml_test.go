package rss

import "testing"

func TestParseOPMLValidWithNestedFolders(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Tech">
      <outline text="Go" type="rss" xmlUrl="https://example.com/go.xml" />
    </outline>
    <outline text="News" type="rss" xmlUrl="https://example.com/news.xml" />
  </body>
</opml>`)

	entries, invalid, err := ParseOPML(data)
	if err != nil {
		t.Fatalf("ParseOPML returned error: %v", err)
	}
	if len(invalid) != 0 {
		t.Fatalf("expected no invalid entries, got %d", len(invalid))
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if len(entries[0].FolderPath) != 1 || entries[0].FolderPath[0] != "Tech" {
		t.Fatalf("expected first entry under Tech folder path, got %#v", entries[0].FolderPath)
	}
}

func TestParseOPMLMalformedXML(t *testing.T) {
	_, _, err := ParseOPML([]byte(`<opml><body><outline></body></opml>`))
	if err == nil {
		t.Fatal("expected ParseOPML to fail for malformed XML")
	}
}

func TestParseOPMLMissingXMLURLMarksInvalid(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Broken Feed" type="rss" />
  </body>
</opml>`)

	entries, invalid, err := ParseOPML(data)
	if err != nil {
		t.Fatalf("ParseOPML returned error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no valid entries, got %d", len(entries))
	}
	if len(invalid) != 1 {
		t.Fatalf("expected one invalid entry, got %d", len(invalid))
	}
	if invalid[0].Reason == "" {
		t.Fatal("expected invalid reason to be populated")
	}
}

func TestParseOPMLInvalidURLMarksInvalid(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Bad Url" type="rss" xmlUrl="ftp://example.com/feed.xml" />
  </body>
</opml>`)

	entries, invalid, err := ParseOPML(data)
	if err != nil {
		t.Fatalf("ParseOPML returned error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no valid entries, got %d", len(entries))
	}
	if len(invalid) != 1 {
		t.Fatalf("expected one invalid entry, got %d", len(invalid))
	}
}

func TestParseOPMLEmptyFile(t *testing.T) {
	_, _, err := ParseOPML([]byte(" \n\t "))
	if err == nil {
		t.Fatal("expected ParseOPML to fail for empty file")
	}
}

func TestParseOPMLRootMustBeOPML(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?><rss><channel></channel></rss>`)
	_, _, err := ParseOPML(data)
	if err == nil {
		t.Fatal("expected ParseOPML to fail for non-opml root element")
	}
}

func TestParseOPMLMissingOutlines(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?><opml version="2.0"><body></body></opml>`)
	_, _, err := ParseOPML(data)
	if err == nil {
		t.Fatal("expected ParseOPML to fail for missing outlines")
	}
}

func TestParseOPMLNoFeedEntriesFound(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Top Folder">
      <outline text="Child Folder"></outline>
    </outline>
  </body>
</opml>`)

	_, _, err := ParseOPML(data)
	if err == nil {
		t.Fatal("expected ParseOPML to fail when no feed entries are present")
	}
}
