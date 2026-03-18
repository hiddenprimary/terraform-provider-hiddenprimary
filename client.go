package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is the API client for hiddenprimary.ch.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// Zone represents a DNS zone.
type Zone struct {
	ID             int64    `json:"id"`
	Name           string   `json:"name"`
	Status         string   `json:"status"`
	Serial         *int64   `json:"serial"`
	DNSSECMode     string   `json:"dnssec_mode"`
	TransferMethod string   `json:"transfer_method"`
	PrimaryIPs     []string `json:"primary_ips,omitempty"`
}

// Plan represents a billing plan.
type Plan struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	MaxZones     int    `json:"max_zones"`
	PriceMonthly int    `json:"price_monthly"`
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

func (c *Client) doRequest(method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshalling request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBytes)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// CreateZone creates a new DNS zone.
func (c *Client) CreateZone(name string, primaryIPs []string) (*Zone, error) {
	payload := map[string]interface{}{
		"name":       name,
		"primary_ips": primaryIPs,
	}

	respBody, err := c.doRequest("POST", "/zones", payload)
	if err != nil {
		return nil, fmt.Errorf("creating zone: %w", err)
	}

	var zone Zone
	if err := json.Unmarshal(respBody, &zone); err != nil {
		return nil, fmt.Errorf("decoding zone response: %w", err)
	}

	return &zone, nil
}

// GetZone retrieves a zone by ID.
func (c *Client) GetZone(id int64) (*Zone, error) {
	respBody, err := c.doRequest("GET", fmt.Sprintf("/zones/%d", id), nil)
	if err != nil {
		return nil, fmt.Errorf("getting zone %d: %w", id, err)
	}

	var zone Zone
	if err := json.Unmarshal(respBody, &zone); err != nil {
		return nil, fmt.Errorf("decoding zone response: %w", err)
	}

	return &zone, nil
}

// ListZones retrieves all zones for the tenant.
func (c *Client) ListZones() ([]Zone, error) {
	respBody, err := c.doRequest("GET", "/zones", nil)
	if err != nil {
		return nil, fmt.Errorf("listing zones: %w", err)
	}

	var result struct {
		Data []Zone `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("decoding zones response: %w", err)
	}

	return result.Data, nil
}

// UpdateZone updates a zone's primary IPs.
func (c *Client) UpdateZone(id int64, primaryIPs []string) error {
	payload := map[string]interface{}{
		"primary_ips": primaryIPs,
	}

	_, err := c.doRequest("PUT", fmt.Sprintf("/zones/%d", id), payload)
	if err != nil {
		return fmt.Errorf("updating zone %d: %w", id, err)
	}

	return nil
}

// DeleteZone deletes a zone by ID.
func (c *Client) DeleteZone(id int64) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/zones/%d", id), nil)
	if err != nil {
		return fmt.Errorf("deleting zone %d: %w", id, err)
	}

	return nil
}

// ListPlans retrieves all available billing plans.
func (c *Client) ListPlans() ([]Plan, error) {
	respBody, err := c.doRequest("GET", "/billing/plans", nil)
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
func (c *Client) TriggerTransfer(id int64) error {
	_, err := c.doRequest("POST", fmt.Sprintf("/zones/%d/transfer", id), nil)
	if err != nil {
		return fmt.Errorf("triggering transfer for zone %d: %w", id, err)
	}

	return nil
}
