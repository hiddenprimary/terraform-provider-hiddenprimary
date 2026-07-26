package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// ErrNotFound is returned by GetZone when the API responds 404, so callers can
// distinguish a genuinely-deleted resource from a transient/auth error and avoid
// wrongly dropping it from Terraform state (TF-1).
var ErrNotFound = errors.New("resource not found")

// Client is the API client for hiddenprimary.ch.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// zonePrimary mirrors the nested objects in the GET /zones/{id} response.
type zonePrimary struct {
	IP string `json:"ip"`
}

// Zone represents a DNS zone. PrimaryIPs is derived from the nested primaries
// array on read (the API does not return a flat primary_ips field) — TF-2.
type Zone struct {
	ID             int64         `json:"id"`
	Name           string        `json:"name"`
	Status         string        `json:"status"`
	Serial         *int64        `json:"serial"`
	TransferMethod string        `json:"transfer_method"`
	Primaries      []zonePrimary `json:"primaries"`
	PrimaryIPs     []string      `json:"-"`
}

// Plan represents a billing plan.
type Plan struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	MaxZones     int    `json:"max_zones"`
	PriceMonthly int    `json:"price_monthly"`
}

// pagination mirrors the API pagination envelope.
type pagination struct {
	NextCursor int64 `json:"next_cursor"`
	HasMore    bool  `json:"has_more"`
}

// NewClient creates a new API client.
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

const maxAttempts = 3

// doRequest performs an API call, honoring the caller's context and retrying
// transient failures (network errors, 429, 5xx) with a short backoff (TF-5). A
// 404 is returned as ErrNotFound (TF-1).
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) ([]byte, error) {
	var bodyBytes []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshalling request body: %w", err)
		}
		bodyBytes = b
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		var reqBody io.Reader
		if bodyBytes != nil {
			reqBody = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reqBody)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		// Named so a support request can be answered from the access log: which
		// provider release made the call.
		req.Header.Set("User-Agent", "terraform-provider-hiddenprimary/"+version)

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("executing request: %w", err)
			if !sleepBackoff(ctx, attempt) {
				return nil, lastErr
			}
			continue
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("reading response body: %w", readErr)
		}

		switch {
		case resp.StatusCode == http.StatusNotFound:
			return nil, ErrNotFound
		case resp.StatusCode >= 200 && resp.StatusCode < 300:
			return respBody, nil
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
			// Transient — retry.
			lastErr = fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
			if !sleepBackoff(ctx, attempt) {
				return nil, lastErr
			}
		default:
			return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
		}
	}
	return nil, lastErr
}

// sleepBackoff waits before the next retry; returns false if there are no more
// attempts or the context is done.
func sleepBackoff(ctx context.Context, attempt int) bool {
	if attempt >= maxAttempts {
		return false
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
		return true
	}
}

// CreateZone creates a new DNS zone.
func (c *Client) CreateZone(ctx context.Context, name string, primaryIPs []string) (*Zone, error) {
	payload := map[string]interface{}{
		"name":        name,
		"primary_ips": primaryIPs,
	}
	respBody, err := c.doRequest(ctx, "POST", "/zones", payload)
	if err != nil {
		return nil, fmt.Errorf("creating zone: %w", err)
	}
	return decodeZone(respBody)
}

// GetZone retrieves a zone by ID. Returns ErrNotFound on 404.
func (c *Client) GetZone(ctx context.Context, id int64) (*Zone, error) {
	respBody, err := c.doRequest(ctx, "GET", fmt.Sprintf("/zones/%d", id), nil)
	if err != nil {
		return nil, err
	}
	return decodeZone(respBody)
}

// decodeZone unmarshals a zone and derives PrimaryIPs from the nested primaries.
func decodeZone(respBody []byte) (*Zone, error) {
	var zone Zone
	if err := json.Unmarshal(respBody, &zone); err != nil {
		return nil, fmt.Errorf("decoding zone response: %w", err)
	}
	zone.PrimaryIPs = make([]string, 0, len(zone.Primaries))
	for _, p := range zone.Primaries {
		zone.PrimaryIPs = append(zone.PrimaryIPs, p.IP)
	}
	return &zone, nil
}

// ListZones retrieves all zones for the tenant, following pagination so larger
// accounts (>1 page) are fully covered (TF-4).
func (c *Client) ListZones(ctx context.Context) ([]Zone, error) {
	var all []Zone
	var cursor int64
	for {
		path := "/zones?limit=100"
		if cursor > 0 {
			path += "&cursor=" + strconv.FormatInt(cursor, 10)
		}
		respBody, err := c.doRequest(ctx, "GET", path, nil)
		if err != nil {
			return nil, fmt.Errorf("listing zones: %w", err)
		}
		var result struct {
			Data       []Zone     `json:"data"`
			Pagination pagination `json:"pagination"`
		}
		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, fmt.Errorf("decoding zones response: %w", err)
		}
		all = append(all, result.Data...)
		if !result.Pagination.HasMore || result.Pagination.NextCursor == 0 {
			break
		}
		cursor = result.Pagination.NextCursor
	}
	return all, nil
}

// UpdateZone updates a zone's primary IPs.
func (c *Client) UpdateZone(ctx context.Context, id int64, primaryIPs []string) error {
	payload := map[string]interface{}{"primary_ips": primaryIPs}
	if _, err := c.doRequest(ctx, "PUT", fmt.Sprintf("/zones/%d", id), payload); err != nil {
		return fmt.Errorf("updating zone %d: %w", id, err)
	}
	return nil
}

// DeleteZone deletes a zone by ID.
func (c *Client) DeleteZone(ctx context.Context, id int64) error {
	if _, err := c.doRequest(ctx, "DELETE", fmt.Sprintf("/zones/%d", id), nil); err != nil {
		return fmt.Errorf("deleting zone %d: %w", id, err)
	}
	return nil
}

// ListPlans retrieves all available billing plans.
func (c *Client) ListPlans(ctx context.Context) ([]Plan, error) {
	respBody, err := c.doRequest(ctx, "GET", "/billing/plans", nil)
	if err != nil {
		return nil, fmt.Errorf("listing plans: %w", err)
	}
	var result struct {
		Data []Plan `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("decoding plans response: %w", err)
	}
	return result.Data, nil
}

// TriggerTransfer triggers a zone transfer.
func (c *Client) TriggerTransfer(ctx context.Context, id int64) error {
	if _, err := c.doRequest(ctx, "POST", fmt.Sprintf("/zones/%d/transfer", id), nil); err != nil {
		return fmt.Errorf("triggering transfer for zone %d: %w", id, err)
	}
	return nil
}
