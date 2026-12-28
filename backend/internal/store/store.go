/*
Package store provides a unified data access layer over SQLite.

All schema management, query construction, and connection pooling are hidden
behind a narrow interface. Callers interact only with domain types and
simple method signatures. Designed for straightforward migration to PostgreSQL
by avoiding SQLite-specific features and using parameterized queries throughout.
*/
package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// --- Domain types ---

type Feed struct {
	ID         int64  `json:"id"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	SourceType string `json:"source_type"` // website, reddit, google_news
	FolderID   *int64 `json:"folder_id"`
	UserID     int64  `json:"user_id"`
	CreatedAt  string `json:"created_at"`
}

type Folder struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
	UserID   int64  `json:"user_id"`
}

type Article struct {
	ID          int64   `json:"id"`
	FeedID      int64   `json:"feed_id"`
	URL         string  `json:"url"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	Author      string  `json:"author"`
	ImageURL    *string `json:"image_url"`
	PublishedAt string  `json:"published_at"`
	CreatedAt   string  `json:"created_at"`
}

type ReadLaterItem struct {
	ID        int64    `json:"id"`
	UserID    int64    `json:"user_id"`
	ArticleID int64    `json:"article_id"`
	AddedAt   string   `json:"added_at"`
	Article   *Article `json:"article,omitempty"`
}

type RecentlyReadItem struct {
	ID        int64    `json:"id"`
	UserID    int64    `json:"user_id"`
	ArticleID int64    `json:"article_id"`
	ReadAt    string   `json:"read_at"`
	Article   *Article `json:"article,omitempty"`
}

type Favorite struct {
	ID         int64  `json:"id"`
	UserID     int64  `json:"user_id"`
	EntityType string `json:"entity_type"` // feed, folder
	EntityID   int64  `json:"entity_id"`
	CreatedAt  string `json:"created_at"`
}

// FeedTree represents a hierarchical view: folders containing feeds.
type FeedTree struct {
	Folder   *Folder    `json:"folder,omitempty"`
	Feeds    []Feed     `json:"feeds"`
	Children []FeedTree `json:"children,omitempty"`
}

// Store hides all database complexity behind a simple interface.
type Store struct {
	db *sql.DB
}

// Open preserves compatibility with older startup code.
func Open(dbPath string) (*Store, error) {
	return New(dbPath)
}

func New(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Migrate preserves compatibility with older callers.
func (s *Store) Migrate() error {
	return s.migrate()
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS folders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			parent_id INTEGER REFERENCES folders(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS feeds (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			url TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			source_type TEXT NOT NULL DEFAULT 'website',
			folder_id INTEGER REFERENCES folders(id) ON DELETE SET NULL,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS articles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			feed_id INTEGER NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
			url TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			author TEXT NOT NULL DEFAULT '',
			image_url TEXT,
			published_at TEXT NOT NULL DEFAULT (datetime('now')),
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			UNIQUE(feed_id, url)
		)`,
		`CREATE TABLE IF NOT EXISTS read_later (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
			added_at TEXT NOT NULL DEFAULT (datetime('now')),
			UNIQUE(user_id, article_id)
		)`,
		`CREATE TABLE IF NOT EXISTS recently_read (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
			read_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS favorites (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			entity_type TEXT NOT NULL,
			entity_id INTEGER NOT NULL,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			UNIQUE(user_id, entity_type, entity_id)
		)`,
		`CREATE TABLE IF NOT EXISTS ai_feeds (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			query TEXT NOT NULL,
			filters TEXT NOT NULL DEFAULT '{}',
			result TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		// Seed a default user for single-user mode
		`INSERT OR IGNORE INTO users (id, email) VALUES (1, 'default@local')`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("exec %q: %w", stmt[:40], err)
		}
	}
	return nil
}

// --- Feeds ---

func (s *Store) ListFeeds(userID int64) ([]Feed, error) {
	rows, err := s.db.Query(
		`SELECT id, url, title, source_type, folder_id, user_id, created_at
		 FROM feeds WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFeeds(rows)
}

func (s *Store) GetFeed(id int64) (*Feed, error) {
	f := &Feed{}
	err := s.db.QueryRow(
		`SELECT id, url, title, source_type, folder_id, user_id, created_at
		 FROM feeds WHERE id = ?`, id,
	).Scan(&f.ID, &f.URL, &f.Title, &f.SourceType, &f.FolderID, &f.UserID, &f.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return f, err
}

func (s *Store) CreateFeed(f *Feed) error {
	res, err := s.db.Exec(
		`INSERT INTO feeds (url, title, source_type, folder_id, user_id) VALUES (?,?,?,?,?)`,
		f.URL, f.Title, f.SourceType, f.FolderID, f.UserID)
	if err != nil {
		return err
	}
	f.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) FeedExistsForUser(userID int64, feedURL string) (bool, error) {
	var count int
	if err := s.db.QueryRow(
		`SELECT COUNT(1) FROM feeds WHERE user_id = ? AND url = ?`,
		userID, feedURL,
	).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) UpdateFeed(f *Feed) error {
	_, err := s.db.Exec(
		`UPDATE feeds SET url=?, title=?, source_type=?, folder_id=? WHERE id=?`,
		f.URL, f.Title, f.SourceType, f.FolderID, f.ID)
	return err
}

func (s *Store) DeleteFeed(id int64) error {
	_, err := s.db.Exec(`DELETE FROM feeds WHERE id=?`, id)
	return err
}

// --- Folders ---

func (s *Store) ListFolders(userID int64) ([]Folder, error) {
	rows, err := s.db.Query(
		`SELECT id, name, parent_id, user_id FROM folders WHERE user_id = ? ORDER BY name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var folders []Folder
	for rows.Next() {
		var f Folder
		if err := rows.Scan(&f.ID, &f.Name, &f.ParentID, &f.UserID); err != nil {
			return nil, err
		}
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

func (s *Store) CreateFolder(f *Folder) error {
	res, err := s.db.Exec(
		`INSERT INTO folders (name, parent_id, user_id) VALUES (?,?,?)`,
		f.Name, f.ParentID, f.UserID)
	if err != nil {
		return err
	}
	f.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) FindFolderByName(userID int64, name string, parentID *int64) (*Folder, error) {
	folder := &Folder{}
	err := s.db.QueryRow(
		`SELECT id, name, parent_id, user_id
		 FROM folders
		 WHERE user_id = ? AND name = ? AND (
		   (parent_id IS NULL AND ? IS NULL) OR parent_id = ?
		 )
		 ORDER BY id ASC
		 LIMIT 1`,
		userID, name, parentID, parentID,
	).Scan(&folder.ID, &folder.Name, &folder.ParentID, &folder.UserID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return folder, nil
}

func (s *Store) GetOrCreateFolder(userID int64, name string, parentID *int64) (*Folder, error) {
	existing, err := s.FindFolderByName(userID, name, parentID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	created := &Folder{
		Name:     name,
		ParentID: parentID,
		UserID:   userID,
	}
	if err := s.CreateFolder(created); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Store) DeleteFolder(id int64) error {
	_, err := s.db.Exec(`DELETE FROM folders WHERE id=?`, id)
	return err
}

// --- Articles ---

func (s *Store) ListArticles(feedID int64, limit, offset int) ([]Article, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(
		`SELECT id, feed_id, url, title, content, author, image_url, published_at, created_at
		 FROM articles WHERE feed_id = ?
		 ORDER BY published_at DESC LIMIT ? OFFSET ?`, feedID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticles(rows)
}

// RecentArticles returns articles across all of a user's feeds, most recent first.
func (s *Store) RecentArticles(userID int64, limit, offset int) ([]Article, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.Query(
		`SELECT a.id, a.feed_id, a.url, a.title, a.content, a.author, a.image_url, a.published_at, a.created_at
		 FROM articles a JOIN feeds f ON a.feed_id = f.id
		 WHERE f.user_id = ?
		 ORDER BY a.published_at DESC LIMIT ? OFFSET ?`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticles(rows)
}

func (s *Store) UpsertArticle(a *Article) error {
	res, err := s.db.Exec(
		`INSERT INTO articles (feed_id, url, title, content, author, image_url, published_at)
		 VALUES (?,?,?,?,?,?,?)
		 ON CONFLICT(feed_id, url) DO UPDATE SET
		   title=excluded.title, content=excluded.content,
		   author=excluded.author, image_url=excluded.image_url`,
		a.FeedID, a.URL, a.Title, a.Content, a.Author, a.ImageURL, a.PublishedAt)
	if err != nil {
		return err
	}
	a.ID, _ = res.LastInsertId()
	return nil
}

// --- Read Later ---

func (s *Store) ListReadLater(userID int64) ([]ReadLaterItem, error) {
	rows, err := s.db.Query(
		`SELECT rl.id, rl.user_id, rl.article_id, rl.added_at,
		        a.id, a.feed_id, a.url, a.title, a.content, a.author, a.image_url, a.published_at, a.created_at
		 FROM read_later rl JOIN articles a ON rl.article_id = a.id
		 WHERE rl.user_id = ? ORDER BY rl.added_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ReadLaterItem
	for rows.Next() {
		var rl ReadLaterItem
		var a Article
		if err := rows.Scan(&rl.ID, &rl.UserID, &rl.ArticleID, &rl.AddedAt,
			&a.ID, &a.FeedID, &a.URL, &a.Title, &a.Content, &a.Author, &a.ImageURL, &a.PublishedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		rl.Article = &a
		items = append(items, rl)
	}
	return items, rows.Err()
}

func (s *Store) AddReadLater(userID, articleID int64) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO read_later (user_id, article_id) VALUES (?,?)`,
		userID, articleID)
	return err
}

func (s *Store) RemoveReadLater(userID, articleID int64) error {
	_, err := s.db.Exec(
		`DELETE FROM read_later WHERE user_id=? AND article_id=?`, userID, articleID)
	return err
}

// --- Recently Read (FIFO, max 10 per user) ---

func (s *Store) ListRecentlyRead(userID int64) ([]RecentlyReadItem, error) {
	rows, err := s.db.Query(
		`SELECT rr.id, rr.user_id, rr.article_id, rr.read_at,
		        a.id, a.feed_id, a.url, a.title, a.content, a.author, a.image_url, a.published_at, a.created_at
		 FROM recently_read rr JOIN articles a ON rr.article_id = a.id
		 WHERE rr.user_id = ? ORDER BY rr.read_at DESC LIMIT 10`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []RecentlyReadItem
	for rows.Next() {
		var rr RecentlyReadItem
		var a Article
		if err := rows.Scan(&rr.ID, &rr.UserID, &rr.ArticleID, &rr.ReadAt,
			&a.ID, &a.FeedID, &a.URL, &a.Title, &a.Content, &a.Author, &a.ImageURL, &a.PublishedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		rr.Article = &a
		items = append(items, rr)
	}
	return items, rows.Err()
}

func (s *Store) RecordRead(userID, articleID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		`DELETE FROM recently_read WHERE user_id=? AND article_id=?`,
		userID, articleID); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT INTO recently_read (user_id, article_id) VALUES (?,?)`,
		userID, articleID); err != nil {
		return err
	}
	// FIFO eviction: keep only the 10 most recent
	if _, err := tx.Exec(
		`DELETE FROM recently_read WHERE user_id=? AND id NOT IN (
			SELECT id FROM recently_read WHERE user_id=? ORDER BY read_at DESC LIMIT 10
		)`, userID, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Favorites ---

func (s *Store) ListFavorites(userID int64) ([]Favorite, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, entity_type, entity_id, created_at
		 FROM favorites WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var favs []Favorite
	for rows.Next() {
		var f Favorite
		if err := rows.Scan(&f.ID, &f.UserID, &f.EntityType, &f.EntityID, &f.CreatedAt); err != nil {
			return nil, err
		}
		favs = append(favs, f)
	}
	return favs, rows.Err()
}

func (s *Store) AddFavorite(userID int64, entityType string, entityID int64) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO favorites (user_id, entity_type, entity_id) VALUES (?,?,?)`,
		userID, entityType, entityID)
	return err
}

func (s *Store) RemoveFavorite(userID int64, entityType string, entityID int64) error {
	_, err := s.db.Exec(
		`DELETE FROM favorites WHERE user_id=? AND entity_type=? AND entity_id=?`,
		userID, entityType, entityID)
	return err
}

// --- Feed Tree ---

// BuildFeedTree returns the hierarchical folder→feed structure for a user.
func (s *Store) BuildFeedTree(userID int64) ([]FeedTree, error) {
	folders, err := s.ListFolders(userID)
	if err != nil {
		return nil, err
	}
	feeds, err := s.ListFeeds(userID)
	if err != nil {
		return nil, err
	}

	folderMap := make(map[int64]*FeedTree)
	var roots []FeedTree

	for i := range folders {
		ft := FeedTree{Folder: &folders[i]}
		folderMap[folders[i].ID] = &ft
	}

	for i := range folders {
		f := &folders[i]
		if f.ParentID != nil {
			if parent, ok := folderMap[*f.ParentID]; ok {
				parent.Children = append(parent.Children, *folderMap[f.ID])
				continue
			}
		}
		roots = append(roots, *folderMap[f.ID])
	}

	// Assign feeds to folders (or to root if no folder)
	var unfoldered []Feed
	for _, feed := range feeds {
		if feed.FolderID != nil {
			if ft, ok := folderMap[*feed.FolderID]; ok {
				ft.Feeds = append(ft.Feeds, feed)
				continue
			}
		}
		unfoldered = append(unfoldered, feed)
	}

	if len(unfoldered) > 0 {
		roots = append([]FeedTree{{Feeds: unfoldered}}, roots...)
	}

	return roots, nil
}

// --- AI Feeds ---

type AIFeed struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Query     string `json:"query"`
	Filters   string `json:"filters"`
	Result    string `json:"result"`
	CreatedAt string `json:"created_at"`
}

func (s *Store) CreateAIFeed(af *AIFeed) error {
	res, err := s.db.Exec(
		`INSERT INTO ai_feeds (user_id, query, filters, result) VALUES (?,?,?,?)`,
		af.UserID, af.Query, af.Filters, af.Result)
	if err != nil {
		return err
	}
	af.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListAIFeeds(userID int64) ([]AIFeed, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, query, filters, result, created_at
		 FROM ai_feeds WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []AIFeed
	for rows.Next() {
		var af AIFeed
		if err := rows.Scan(&af.ID, &af.UserID, &af.Query, &af.Filters, &af.Result, &af.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, af)
	}
	return items, rows.Err()
}

// --- Source Discovery ---

// DiscoverRSSFromURL fetches a webpage and extracts RSS feed URLs from link tags.
// Moved here because it's a data concern (what feeds to store).
func DiscoverRSSFromURL(pageURL string) ([]string, error) {
	// Delegated to the rss package; this is just a convenience re-export.
	return nil, fmt.Errorf("use rss.DiscoverFeeds instead")
}

// --- helpers ---

func scanFeeds(rows *sql.Rows) ([]Feed, error) {
	var feeds []Feed
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.URL, &f.Title, &f.SourceType, &f.FolderID, &f.UserID, &f.CreatedAt); err != nil {
			return nil, err
		}
		feeds = append(feeds, f)
	}
	return feeds, rows.Err()
}

func scanArticles(rows *sql.Rows) ([]Article, error) {
	var articles []Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.FeedID, &a.URL, &a.Title, &a.Content, &a.Author, &a.ImageURL, &a.PublishedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

// now returns the current time in a database-friendly format.
func now() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}

// BuildRedditRSS accepts a bare name, r/name or /r/name.
func BuildRedditRSS(subreddit string) (title, feedURL string) {
	name := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(subreddit), "/"), "r/")
	if name == "" {
		return "", ""
	}
	return "r/" + name, fmt.Sprintf("https://www.reddit.com/r/%s.rss", url.PathEscape(name))
}

// BuildGoogleNewsRSS constructs an RSS URL for a Google News topic.
func BuildGoogleNewsRSS(topic string) string {
	return fmt.Sprintf("https://news.google.com/rss/search?q=%s&hl=en-US&gl=US&ceid=US:en", url.QueryEscape(topic))
}
