package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// APIError represents an error returned by the Verkada Command API.
type APIError struct {
	StatusCode int
	ErrorCode  string
	Message    string
	RawBody    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("verkada api error (status %d, code=%s): %s", e.StatusCode, e.ErrorCode, e.Message)
	}
	return fmt.Sprintf("verkada api error (status %d): %s", e.StatusCode, e.RawBody)
}

// IsNotFound returns true if err is a 404 APIError.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// IsForbidden returns true if err is a 403 or 401 APIError.
func IsForbidden(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && (apiErr.StatusCode == http.StatusForbidden || apiErr.StatusCode == http.StatusUnauthorized)
}

// ClientConfig holds connection settings for a Verkada Command organization.
type ClientConfig struct {
	APIKey      string
	AudioAPIKey string // Optional separate key for Camera Audio endpoints
	Region      string // us, us-oh, eu, au, gov
	BaseURL     string // Optional explicit base URL override (e.g. for mock server)
	HTTPClient  *http.Client
}

// Client communicates with the Verkada Command v2 API using automatic short-lived token exchange.
type Client struct {
	baseURL     string
	apiKey      string
	audioAPIKey string
	httpClient  *http.Client

	mu          sync.Mutex
	token       string
	tokenExpiry time.Time
	audioToken  string
	audioExpiry time.Time
}

// NewClient creates a new Verkada Command API client.
func NewClient(cfg ClientConfig) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("verkada API key is required")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = RegionBaseURL(cfg.Region)
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{
		baseURL:     baseURL,
		apiKey:      strings.TrimSpace(cfg.APIKey),
		audioAPIKey: strings.TrimSpace(cfg.AudioAPIKey),
		httpClient:  hc,
	}, nil
}

// BaseURL returns the resolved base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// HasAudioKey returns true when a dedicated Camera Audio API key is configured.
func (c *Client) HasAudioKey() bool {
	return c.audioAPIKey != ""
}

// getToken retrieves a cached 30-minute API token (refreshed after 25m) or exchanges the API key.
func (c *Client) getToken(ctx context.Context, useAudioKey bool, forceRefresh bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := c.apiKey
	tok := c.token
	exp := c.tokenExpiry
	if useAudioKey && c.audioAPIKey != "" {
		key = c.audioAPIKey
		tok = c.audioToken
		exp = c.audioExpiry
	}

	if !forceRefresh && tok != "" && time.Now().Before(exp) {
		return tok, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/token", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", key)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("token exchange failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", parseAPIError(resp.StatusCode, body)
	}
	var parsed struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("invalid token response: %w", err)
	}
	if parsed.Token == "" {
		return "", errors.New("empty token returned from /token")
	}

	expiry := time.Now().Add(25 * time.Minute)
	if useAudioKey && c.audioAPIKey != "" {
		c.audioToken = parsed.Token
		c.audioExpiry = expiry
	} else {
		c.token = parsed.Token
		c.tokenExpiry = expiry
	}
	return parsed.Token, nil
}

// TestConnection verifies credentials by performing a fresh token exchange.
func (c *Client) TestConnection(ctx context.Context) error {
	_, err := c.getToken(ctx, false, true)
	return err
}

func parseAPIError(status int, body []byte) *APIError {
	apiErr := &APIError{
		StatusCode: status,
		RawBody:    strings.TrimSpace(string(body)),
	}
	var payload struct {
		ErrorCode string `json:"error_code"`
		Message   string `json:"message"`
	}
	if json.Unmarshal(body, &payload) == nil {
		apiErr.ErrorCode = payload.ErrorCode
		apiErr.Message = payload.Message
	}
	return apiErr
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, reqBody any, out any, useAudioKey bool) error {
	var rawReq []byte
	if reqBody != nil {
		var err error
		rawReq, err = json.Marshal(reqBody)
		if err != nil {
			return err
		}
	}

	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		tok, err := c.getToken(ctx, useAudioKey, attempt > 0 && isUnauthorized(lastErr))
		if err != nil {
			return err
		}

		var bodyReader io.Reader
		if rawReq != nil {
			bodyReader = bytes.NewReader(rawReq)
		}
		req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
		if err != nil {
			return err
		}
		req.Header.Set("x-verkada-auth", tok)
		req.Header.Set("Accept", "application/json")
		if rawReq != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}
		respBytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}

		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 {
			lastErr = parseAPIError(resp.StatusCode, respBytes)
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			lastErr = parseAPIError(resp.StatusCode, respBytes)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
			}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return parseAPIError(resp.StatusCode, respBytes)
		}
		if out != nil && len(bytes.TrimSpace(respBytes)) > 0 {
			if err := json.Unmarshal(respBytes, out); err != nil {
				return fmt.Errorf("failed to decode %s %s response: %w", method, path, err)
			}
		}
		return nil
	}
	return lastErr
}

func (c *Client) doMultipart(ctx context.Context, path string, fields map[string]string, fileField, fileName string, fileContent []byte, out any) error {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if v == "" {
			continue
		}
		if err := mw.WriteField(k, v); err != nil {
			return err
		}
	}
	fw, err := mw.CreateFormFile(fileField, fileName)
	if err != nil {
		return err
	}
	if _, err := fw.Write(fileContent); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}

	tok, err := c.getToken(ctx, false, false)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("x-verkada-auth", tok)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, respBytes)
	}
	if out != nil && len(bytes.TrimSpace(respBytes)) > 0 {
		return json.Unmarshal(respBytes, out)
	}
	return nil
}

func isUnauthorized(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized
}

// paginate fetches all cursor-paginated items from a GET endpoint returning { "items": [...], "cursor": "..." }.
func paginate[T any](ctx context.Context, c *Client, path string, baseQuery url.Values) ([]T, error) {
	var all []T
	cursor := ""
	for page := 0; page < 500; page++ {
		q := url.Values{}
		for k, vals := range baseQuery {
			for _, v := range vals {
				q.Add(k, v)
			}
		}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var resp struct {
			Items  []T    `json:"items"`
			Cursor string `json:"cursor"`
		}
		if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &resp, false); err != nil {
			return nil, err
		}
		all = append(all, resp.Items...)
		if resp.Cursor == "" || len(resp.Items) == 0 {
			break
		}
		cursor = resp.Cursor
	}
	return all, nil
}
