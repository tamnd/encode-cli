// Package encode is the library behind the encode command line:
// the HTTP client, request shaping, and the typed data models for the
// ENCODE (Encyclopedia of DNA Elements) Project.
//
// The Client here is the spine every command shares. It sets a real
// User-Agent, paces requests so a busy session stays polite, and retries the
// transient failures (429 and 5xx) that any public API throws under load.
// Build your endpoint calls and JSON decoding on top of it.
package encode

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// DefaultUserAgent identifies the client to the ENCODE portal.
const DefaultUserAgent = "encode-cli/0.1.0 (github.com/tamnd/encode-cli)"

// Host is the ENCODE portal hostname this client talks to, and the host the
// URI driver in domain.go claims.
const Host = "www.encodeproject.org"

// BaseURL is the root every request is built from.
const BaseURL = "https://" + Host

// Config holds the runtime settings for the ENCODE client.
type Config struct {
	BaseURL   string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
	UserAgent string
}

// DefaultConfig returns a Config with sensible defaults: 400ms rate limit,
// 3 retries, and a 30s timeout — staying well within ENCODE's request limits.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		Rate:      400 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
		UserAgent: DefaultUserAgent,
	}
}

// Client talks to the ENCODE portal over HTTPS.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient returns a Client using the given Config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

func (c *Client) wait() {
	if c.cfg.Rate > 0 {
		if since := time.Since(c.last); since < c.cfg.Rate {
			time.Sleep(c.cfg.Rate - since)
		}
	}
	c.last = time.Now()
}

func (c *Client) get(ctx context.Context, rawURL string, out any) error {
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			d := time.Duration(attempt) * 500 * time.Millisecond
			if d > 5*time.Second {
				d = 5 * time.Second
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(d):
			}
		}
		c.wait()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", c.cfg.UserAgent)
		req.Header.Set("Accept", "application/json")
		resp, err := c.http.Do(req)
		if err != nil {
			if attempt < c.cfg.Retries {
				continue
			}
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			if attempt < c.cfg.Retries {
				continue
			}
			return fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return fmt.Errorf("all retries exhausted")
}

// --- wire types (unexported) ---

type wireExperiment struct {
	ID               string `json:"@id"`
	Accession        string `json:"accession"`
	AssayTitle       string `json:"assay_title"`
	AssayTermName    string `json:"assay_term_name"`
	BiosampleSummary string `json:"biosample_summary"`
	Status           string `json:"status"`
	DateReleased     string `json:"date_released"`
}

type wireFile struct {
	ID          string `json:"@id"`
	Accession   string `json:"accession"`
	FileType    string `json:"file_type"`
	OutputType  string `json:"output_type"`
	FileSize    int64  `json:"file_size"`
	Status      string `json:"status"`
	DateCreated string `json:"date_created"`
}

type wireSearchResp struct {
	Total int                `json:"total"`
	Graph []json.RawMessage  `json:"@graph"`
}

// --- public types ---

// Experiment is a single ENCODE experiment record.
type Experiment struct {
	ID        string `json:"id"                    kit:"id"`
	Accession string `json:"accession"`
	AssayTitle string `json:"assay_title,omitempty"`
	Biosample string `json:"biosample,omitempty"`
	Status    string `json:"status,omitempty"`
	Released  string `json:"date_released,omitempty"`
}

// File is a single ENCODE file record.
type File struct {
	ID         string `json:"id"               kit:"id"`
	Accession  string `json:"accession"`
	FileType   string `json:"file_type,omitempty"`
	OutputType string `json:"output_type,omitempty"`
	FileSize   int64  `json:"file_size,omitempty"`
	Status     string `json:"status,omitempty"`
}

func toExperiment(w wireExperiment) *Experiment {
	return &Experiment{
		ID:        w.Accession,
		Accession: w.Accession,
		AssayTitle: w.AssayTitle,
		Biosample: w.BiosampleSummary,
		Status:    w.Status,
		Released:  w.DateReleased,
	}
}

func toFile(w wireFile) *File {
	return &File{
		ID:         w.Accession,
		Accession:  w.Accession,
		FileType:   w.FileType,
		OutputType: w.OutputType,
		FileSize:   w.FileSize,
		Status:     w.Status,
	}
}

// SearchExperiments searches ENCODE for experiment records. assayType filters
// by assay title (e.g. "Hi-C", "ChIP-seq"); status filters by release status.
// Returns the matching experiments, the total hit count, and any error.
func (c *Client) SearchExperiments(ctx context.Context, assayType, status string, limit int) ([]*Experiment, int, error) {
	u := fmt.Sprintf("%s/search/?type=Experiment&format=json&limit=%d", c.cfg.BaseURL, limit)
	if assayType != "" {
		u += "&assay_title=" + url.QueryEscape(assayType)
	}
	if status != "" {
		u += "&status=" + url.QueryEscape(status)
	}
	var w wireSearchResp
	if err := c.get(ctx, u, &w); err != nil {
		return nil, 0, err
	}
	exps := make([]*Experiment, 0, len(w.Graph))
	for _, raw := range w.Graph {
		var we wireExperiment
		if err := json.Unmarshal(raw, &we); err != nil {
			continue
		}
		exps = append(exps, toExperiment(we))
	}
	return exps, w.Total, nil
}

// SearchFiles searches ENCODE for file records. fileType filters by file type
// (e.g. "bam", "fastq", "bigwig"). Returns the matching files, total count, and
// any error.
func (c *Client) SearchFiles(ctx context.Context, fileType string, limit int) ([]*File, int, error) {
	u := fmt.Sprintf("%s/search/?type=File&format=json&limit=%d", c.cfg.BaseURL, limit)
	if fileType != "" {
		u += "&file_type=" + url.QueryEscape(fileType)
	}
	var w wireSearchResp
	if err := c.get(ctx, u, &w); err != nil {
		return nil, 0, err
	}
	files := make([]*File, 0, len(w.Graph))
	for _, raw := range w.Graph {
		var wf wireFile
		if err := json.Unmarshal(raw, &wf); err != nil {
			continue
		}
		files = append(files, toFile(wf))
	}
	return files, w.Total, nil
}

// GetExperiment fetches a single ENCODE experiment by its accession (e.g.
// ENCSR961MEG). The portal auto-redirects /<accession>?format=json to the
// canonical path.
func (c *Client) GetExperiment(ctx context.Context, accession string) (*Experiment, error) {
	u := fmt.Sprintf("%s/%s?format=json", c.cfg.BaseURL, accession)
	var we wireExperiment
	if err := c.get(ctx, u, &we); err != nil {
		return nil, err
	}
	if we.Accession == "" {
		return nil, fmt.Errorf("experiment %s not found", accession)
	}
	return toExperiment(we), nil
}
