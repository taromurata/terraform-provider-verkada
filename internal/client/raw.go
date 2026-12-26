package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DoRaw executes an arbitrary Verkada Command API HTTP request using the provider's
// automatic /token exchange, 401 token refresh, and 429 exponential backoff.
// This powers the generic `verkada_api_resource` and `data "verkada_api_request"`
// so users can adopt any new Verkada endpoint on Day 0 without waiting for a provider update.
func (c *Client) DoRaw(ctx context.Context, method, path string, query map[string]string, body []byte, useAudioKey bool) (int, []byte, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	fullURL := c.baseURL + path
	if len(query) > 0 {
		q := url.Values{}
		for k, v := range query {
			q.Set(k, v)
		}
		if strings.Contains(fullURL, "?") {
			fullURL += "&" + q.Encode()
		} else {
			fullURL += "?" + q.Encode()
		}
	}

	var lastErr error
	var lastStatus int
	var lastResp []byte
	for attempt := 0; attempt < 4; attempt++ {
		tok, err := c.getToken(ctx, useAudioKey, attempt > 0 && isUnauthorized(lastErr))
		if err != nil {
			return 0, nil, err
		}

		var reader io.Reader
		if len(body) > 0 {
			reader = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), fullURL, reader)
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("x-verkada-auth", tok)
		req.Header.Set("Accept", "application/json")
		if len(body) > 0 {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return 0, nil, err
		}
		respBytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return resp.StatusCode, nil, readErr
		}
		lastStatus = resp.StatusCode
		lastResp = respBytes

		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 {
			lastErr = parseAPIError(resp.StatusCode, respBytes)
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			lastErr = parseAPIError(resp.StatusCode, respBytes)
			select {
			case <-ctx.Done():
				return resp.StatusCode, respBytes, ctx.Err()
			case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
			}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return resp.StatusCode, respBytes, parseAPIError(resp.StatusCode, respBytes)
		}
		return resp.StatusCode, respBytes, nil
	}
	return lastStatus, lastResp, lastErr
}

// DoRawPaginated follows Verkada v2 cursor pagination (merging the `items` array across all pages).
func (c *Client) DoRawPaginated(ctx context.Context, method, path string, query map[string]string, body []byte, useAudioKey bool) ([]byte, int, error) {
	var mergedItems []json.RawMessage
	var lastObj map[string]json.RawMessage
	cursor := ""

	for page := 0; page < 500; page++ {
		q := map[string]string{}
		for k, v := range query {
			q[k] = v
		}
		if cursor != "" {
			q["cursor"] = cursor
		}
		_, raw, err := c.DoRaw(ctx, method, path, q, body, useAudioKey)
		if err != nil {
			return nil, 0, err
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			// Not a JSON object — return raw body as-is
			return raw, 0, nil
		}
		lastObj = obj

		itemsRaw, hasItems := obj["items"]
		if !hasItems {
			// Not a paginated items collection
			return raw, 0, nil
		}
		var pageItems []json.RawMessage
		if err := json.Unmarshal(itemsRaw, &pageItems); err != nil {
			return raw, 0, nil
		}
		mergedItems = append(mergedItems, pageItems...)

		var nextCursor string
		if cRaw, ok := obj["cursor"]; ok {
			_ = json.Unmarshal(cRaw, &nextCursor)
		}
		if nextCursor == "" || len(pageItems) == 0 {
			break
		}
		cursor = nextCursor
	}

	if lastObj == nil {
		return []byte(`{"items":[]}`), 0, nil
	}
	if mergedItems == nil {
		mergedItems = []json.RawMessage{}
	}
	itemsBytes, err := json.Marshal(mergedItems)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal merged items: %w", err)
	}
	lastObj["items"] = itemsBytes
	delete(lastObj, "cursor")
	out, err := json.Marshal(lastObj)
	return out, len(mergedItems), err
}
