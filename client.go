package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// Dashboard is the API representation of a dashboard.
type Dashboard struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

// Widget is the API representation of a widget nested under a dashboard.
type Widget struct {
	ID          string `json:"id,omitempty"`
	DashboardID string `json:"dashboard_id,omitempty"`
	Type        string `json:"type"`
	Title       string `json:"title,omitempty"`
	Config      string `json:"config,omitempty"`
	PositionX   int    `json:"position_x"`
	PositionY   int    `json:"position_y"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

// DataSource is the API representation of a data source.
type DataSource struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	URL         string `json:"url,omitempty"`
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	AccessToken string `json:"access_token,omitempty"`
	JSONData    string `json:"json_data,omitempty"`
}

// notFoundError marks a 404 from the API so callers can clear state instead
// of failing (Terraform convention for externally deleted resources).
type notFoundError struct{ path string }

func (e *notFoundError) Error() string { return fmt.Sprintf("resource not found: %s", e.path) }

func isNotFound(err error) bool {
	_, ok := err.(*notFoundError)
	return ok
}

// makeRequest performs an authenticated JSON request against the dashboard
// API. body (if non-nil) is JSON-encoded; out (if non-nil) receives the
// decoded response body.
func (c *Config) makeRequest(method, path string, body interface{}, out interface{}) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.APIURL+path, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	if os.Getenv("TF_LOG") != "" {
		log.Printf("[DEBUG] dashboard API request: %s %s", method, path)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	if os.Getenv("TF_LOG") != "" {
		log.Printf("[DEBUG] dashboard API response: %s %s -> %d", method, path, resp.StatusCode)
	}

	if resp.StatusCode == http.StatusNotFound {
		return &notFoundError{path: path}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("%s %s: unexpected status %d: %s", method, path, resp.StatusCode, msg)
	}

	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decoding response from %s %s: %w", method, path, err)
		}
	}
	return nil
}
