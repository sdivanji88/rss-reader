package handler

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"rss-reader/backend/internal/rss"
	"rss-reader/backend/internal/store"
)

type opmlImportInvalid struct {
	URL    string `json:"url"`
	Title  string `json:"title,omitempty"`
	Reason string `json:"reason"`
}

type opmlImportSkipped struct {
	URL    string `json:"url"`
	Reason string `json:"reason"`
}

type opmlImportFailed struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
	Error string `json:"error"`
}

type opmlImportSummary struct {
	Created           int `json:"created"`
	SkippedDuplicates int `json:"skipped_duplicates"`
	Invalid           int `json:"invalid"`
	Failed            int `json:"failed"`
}

type opmlImportResponse struct {
	Created           []store.Feed        `json:"created"`
	SkippedDuplicates []opmlImportSkipped `json:"skipped_duplicates"`
	Invalid           []opmlImportInvalid `json:"invalid"`
	Failed            []opmlImportFailed  `json:"failed"`
	Summary           opmlImportSummary   `json:"summary"`
}

func (h *Handler) addOPML(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	payload, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "unable to read uploaded file")
		return
	}

	entries, invalidEntries, err := rss.ParseOPML(payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	fallbackFolderID, err := h.resolveOPMLFallbackFolder(defaultUserID(), r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := opmlImportResponse{
		Created:           make([]store.Feed, 0, len(entries)),
		SkippedDuplicates: make([]opmlImportSkipped, 0),
		Invalid:           make([]opmlImportInvalid, 0, len(invalidEntries)),
		Failed:            make([]opmlImportFailed, 0),
	}

	for _, item := range invalidEntries {
		response.Invalid = append(response.Invalid, opmlImportInvalid{
			URL:    item.URL,
			Title:  item.Title,
			Reason: item.Reason,
		})
	}

	seenInUpload := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if _, exists := seenInUpload[entry.URL]; exists {
			response.SkippedDuplicates = append(response.SkippedDuplicates, opmlImportSkipped{
				URL:    entry.URL,
				Reason: "duplicate in uploaded file",
			})
			continue
		}
		seenInUpload[entry.URL] = struct{}{}

		exists, err := h.store.FeedExistsForUser(defaultUserID(), entry.URL)
		if err != nil {
			response.Failed = append(response.Failed, opmlImportFailed{
				URL:   entry.URL,
				Title: entry.Title,
				Error: err.Error(),
			})
			continue
		}
		if exists {
			response.SkippedDuplicates = append(response.SkippedDuplicates, opmlImportSkipped{
				URL:    entry.URL,
				Reason: "already followed",
			})
			continue
		}

		folderID, err := h.resolveEntryFolder(defaultUserID(), fallbackFolderID, entry.FolderPath)
		if err != nil {
			response.Failed = append(response.Failed, opmlImportFailed{
				URL:   entry.URL,
				Title: entry.Title,
				Error: err.Error(),
			})
			continue
		}

		title := strings.TrimSpace(entry.Title)
		if title == "" {
			title, _ = rss.FetchFeedTitle(entry.URL)
			if title == "" {
				title = entry.URL
			}
		}

		feed := &store.Feed{
			URL:        entry.URL,
			Title:      title,
			SourceType: "website",
			FolderID:   folderID,
			UserID:     defaultUserID(),
		}
		if err := h.store.CreateFeed(feed); err != nil {
			response.Failed = append(response.Failed, opmlImportFailed{
				URL:   entry.URL,
				Title: title,
				Error: err.Error(),
			})
			continue
		}

		go h.fetchAndStoreArticles(feed.ID, feed.URL)
		response.Created = append(response.Created, *feed)
	}

	response.Summary = opmlImportSummary{
		Created:           len(response.Created),
		SkippedDuplicates: len(response.SkippedDuplicates),
		Invalid:           len(response.Invalid),
		Failed:            len(response.Failed),
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *Handler) resolveOPMLFallbackFolder(userID int64, r *http.Request) (*int64, error) {
	targetMode := strings.ToLower(strings.TrimSpace(r.FormValue("target_mode")))
	folderIDStr := strings.TrimSpace(r.FormValue("folder_id"))
	newFolderName := strings.TrimSpace(r.FormValue("new_folder_name"))

	switch targetMode {
	case "", "none":
		return nil, nil
	case "existing":
		if folderIDStr == "" {
			return nil, nil
		}
		parsed, err := strconv.ParseInt(folderIDStr, 10, 64)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("invalid folder_id")
		}
		return &parsed, nil
	case "new":
		if newFolderName == "" {
			return nil, fmt.Errorf("new_folder_name is required when target_mode=new")
		}
		folder, err := h.store.GetOrCreateFolder(userID, newFolderName, nil)
		if err != nil {
			return nil, err
		}
		return &folder.ID, nil
	default:
		return nil, fmt.Errorf("invalid target_mode")
	}
}

func (h *Handler) resolveEntryFolder(userID int64, baseFolderID *int64, path []string) (*int64, error) {
	parentID := baseFolderID
	for _, part := range path {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		folder, err := h.store.GetOrCreateFolder(userID, name, parentID)
		if err != nil {
			return nil, err
		}
		parentID = &folder.ID
	}
	return parentID, nil
}
