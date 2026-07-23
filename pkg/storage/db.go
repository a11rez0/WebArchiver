package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type Storage struct {
	db      *sql.DB
	blobDir string
}

type ArchivedResponse struct {
	URL        string
	Method     string
	ReqHeaders http.Header
	Status     int
	ResHeaders http.Header
	MimeType   string
	BlobHash   string
}

func NewStorage(dbPath, blobDir string) (*Storage, error) {
	if err := os.MkdirAll(blobDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create blob directory: %v", err)
	}

	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %v", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite db: %v", err)
	}

	if err := initDB(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Storage{
		db:      db,
		blobDir: blobDir,
	}, nil
}

func initDB(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS responses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT,
		method TEXT,
		req_headers TEXT,
		status INTEGER,
		res_headers TEXT,
		mime_type TEXT,
		blob_hash TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_url_method ON responses(url, method);
	`
	_, err := db.Exec(query)
	return err
}

func (s *Storage) SaveResponse(res *ArchivedResponse) error {
	reqHeadersBytes, _ := json.Marshal(res.ReqHeaders)
	resHeadersBytes, _ := json.Marshal(res.ResHeaders)

	query := `
	INSERT INTO responses (url, method, req_headers, status, res_headers, mime_type, blob_hash)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := s.db.Exec(query, res.URL, res.Method, string(reqHeadersBytes), res.Status, string(resHeadersBytes), res.MimeType, res.BlobHash)
	return err
}

func (s *Storage) GetResponse(url, method string) (*ArchivedResponse, error) {
	query := `
	SELECT req_headers, status, res_headers, mime_type, blob_hash
	FROM responses
	WHERE url = ? AND method = ?
	ORDER BY timestamp DESC
	LIMIT 1
	`
	row := s.db.QueryRow(query, url, method)

	var reqHeadersStr, resHeadersStr string
	var status int
	var mimeType, blobHash string

	err := row.Scan(&reqHeadersStr, &status, &resHeadersStr, &mimeType, &blobHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, err
	}

	var reqHeaders, resHeaders http.Header
	json.Unmarshal([]byte(reqHeadersStr), &reqHeaders)
	json.Unmarshal([]byte(resHeadersStr), &resHeaders)

	return &ArchivedResponse{
		URL:        url,
		Method:     method,
		ReqHeaders: reqHeaders,
		Status:     status,
		ResHeaders: resHeaders,
		MimeType:   mimeType,
		BlobHash:   blobHash,
	}, nil
}

func (s *Storage) Clear() error {
	_, err := s.db.Exec("DELETE FROM responses")
	if err != nil {
		return err
	}

	files, err := os.ReadDir(s.blobDir)
	if err != nil {
		return err
	}

	for _, f := range files {
		os.Remove(filepath.Join(s.blobDir, f.Name()))
	}
	return nil
}

type SiteInfo struct {
	URL   string
	Count int
}

func (s *Storage) ListSites() ([]SiteInfo, error) {
	// Group by domain or just base URL? We will just group by exact URL for simplicity,
	// but the UI might want a simpler list. Let's list base URLs.
	query := `
	SELECT url, COUNT(*)
	FROM responses
	GROUP BY url
	ORDER BY COUNT(*) DESC
	LIMIT 100
	`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sites []SiteInfo
	for rows.Next() {
		var url string
		var count int
		if err := rows.Scan(&url, &count); err != nil {
			return nil, err
		}

		// Optional: strip query params to show base URL
		if idx := strings.Index(url, "?"); idx != -1 {
			url = url[:idx]
		}

		sites = append(sites, SiteInfo{URL: url, Count: count})
	}
	return sites, nil
}
