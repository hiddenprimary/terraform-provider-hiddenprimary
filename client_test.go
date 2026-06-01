package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTestServer creates a mock API server and returns it along with a Client pointing to it.
func newTestServer(handler http.HandlerFunc) (*httptest.Server, *Client) {
	server := httptest.NewServer(handler)
	client := NewClient(server.URL, "test-api-key")
	return server, client
}

func TestNewClient(t *testing.T) {
	client := NewClient("https://api.example.com", "my-key")

	if client.BaseURL != "https://api.example.com" {
		t.Errorf("expected BaseURL %q, got %q", "https://api.example.com", client.BaseURL)
	}
	if client.APIKey != "my-key" {
		t.Errorf("expected APIKey %q, got %q", "my-key", client.APIKey)
	}
	if client.HTTPClient == nil {
		t.Fatal("expected HTTPClient to be non-nil")
	}
}

func TestAuthorizationHeaderSent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-secret-key" {
			t.Errorf("expected Authorization header %q, got %q", "Bearer test-secret-key", auth)
		}
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" {
			t.Errorf("expected Content-Type %q, got %q", "application/json", contentType)
		}
		accept := r.Header.Get("Accept")
		if accept != "application/json" {
			t.Errorf("expected Accept %q, got %q", "application/json", accept)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-secret-key")
	_, _ = client.ListZones(context.Background())
}

func TestCreateZone(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/zones" {
			t.Errorf("expected path /zones, got %s", r.URL.Path)
		}

		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if payload["name"] != "example.com" {
			t.Errorf("expected name %q, got %v", "example.com", payload["name"])
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(Zone{
			ID:             1,
			Name:           "example.com",
			Status:         "pending",
			TransferMethod: "axfr",
			Primaries:      []zonePrimary{{IP: "1.2.3.4"}},
		})
	})
	defer server.Close()

	zone, err := client.CreateZone(context.Background(), "example.com", []string{"1.2.3.4"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if zone.ID != 1 {
		t.Errorf("expected ID 1, got %d", zone.ID)
	}
	if zone.Name != "example.com" {
		t.Errorf("expected Name %q, got %q", "example.com", zone.Name)
	}
	if zone.Status != "pending" {
		t.Errorf("expected Status %q, got %q", "pending", zone.Status)
	}
	if len(zone.PrimaryIPs) != 1 || zone.PrimaryIPs[0] != "1.2.3.4" {
		t.Errorf("expected PrimaryIPs [1.2.3.4], got %v", zone.PrimaryIPs)
	}
}

func TestCreateZone_HTTPError(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid zone name"}`))
	})
	defer server.Close()

	_, err := client.CreateZone(context.Background(), "bad!", []string{"1.2.3.4"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateZone_InvalidJSON(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`not json`))
	})
	defer server.Close()

	_, err := client.CreateZone(context.Background(), "example.com", []string{"1.2.3.4"})
	if err == nil {
		t.Fatal("expected error for invalid JSON response, got nil")
	}
}

func TestGetZone(t *testing.T) {
	serial := int64(2024010101)
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/zones/42" {
			t.Errorf("expected path /zones/42, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Zone{
			ID:             42,
			Name:           "test.ch",
			Status:         "active",
			Serial:         &serial,
			TransferMethod: "axfr",
			Primaries:      []zonePrimary{{IP: "10.0.0.1"}, {IP: "10.0.0.2"}},
		})
	})
	defer server.Close()

	zone, err := client.GetZone(context.Background(), 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if zone.ID != 42 {
		t.Errorf("expected ID 42, got %d", zone.ID)
	}
	if zone.Name != "test.ch" {
		t.Errorf("expected Name %q, got %q", "test.ch", zone.Name)
	}
	if zone.Serial == nil || *zone.Serial != 2024010101 {
		t.Errorf("expected Serial 2024010101, got %v", zone.Serial)
	}
	if len(zone.PrimaryIPs) != 2 {
		t.Errorf("expected 2 PrimaryIPs, got %d", len(zone.PrimaryIPs))
	}
}

func TestGetZone_NotFound(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"zone not found"}`))
	})
	defer server.Close()

	_, err := client.GetZone(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestGetZone_InvalidJSON(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{broken`))
	})
	defer server.Close()

	_, err := client.GetZone(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestListZones(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/zones" {
			t.Errorf("expected path /zones, got %s", r.URL.Path)
		}

		resp := struct {
			Data []Zone `json:"data"`
		}{
			Data: []Zone{
				{ID: 1, Name: "a.ch", Status: "active"},
				{ID: 2, Name: "b.ch", Status: "pending"},
			},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	zones, err := client.ListZones(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(zones) != 2 {
		t.Fatalf("expected 2 zones, got %d", len(zones))
	}
	if zones[0].Name != "a.ch" {
		t.Errorf("expected first zone name %q, got %q", "a.ch", zones[0].Name)
	}
	if zones[1].Name != "b.ch" {
		t.Errorf("expected second zone name %q, got %q", "b.ch", zones[1].Name)
	}
}

func TestListZones_Empty(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data":[]}`))
	})
	defer server.Close()

	zones, err := client.ListZones(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(zones) != 0 {
		t.Errorf("expected 0 zones, got %d", len(zones))
	}
}

func TestListZones_InvalidJSON(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`not valid json`))
	})
	defer server.Close()

	_, err := client.ListZones(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestUpdateZone(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if r.URL.Path != "/zones/10" {
			t.Errorf("expected path /zones/10, got %s", r.URL.Path)
		}

		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode body: %v", err)
		}
		ips, ok := payload["primary_ips"].([]interface{})
		if !ok {
			t.Fatalf("expected primary_ips array, got %T", payload["primary_ips"])
		}
		if len(ips) != 2 {
			t.Errorf("expected 2 IPs, got %d", len(ips))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer server.Close()

	err := client.UpdateZone(context.Background(), 10, []string{"10.0.0.1", "10.0.0.2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateZone_ServerError(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal error"}`))
	})
	defer server.Close()

	err := client.UpdateZone(context.Background(), 10, []string{"10.0.0.1"})
	if err == nil {
		t.Fatal("expected error for 500, got nil")
	}
}

func TestDeleteZone(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/zones/5" {
			t.Errorf("expected path /zones/5, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	defer server.Close()

	err := client.DeleteZone(context.Background(), 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteZone_NotFound(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"zone not found"}`))
	})
	defer server.Close()

	err := client.DeleteZone(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestListPlans(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/billing/plans" {
			t.Errorf("expected path /billing/plans, got %s", r.URL.Path)
		}

		resp := struct {
			Data []Plan `json:"data"`
		}{
			Data: []Plan{
				{ID: 1, Name: "free", MaxZones: 1, PriceMonthly: 0},
				{ID: 2, Name: "pro", MaxZones: 100, PriceMonthly: 999},
			},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	plans, err := client.ListPlans(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plans) != 2 {
		t.Fatalf("expected 2 plans, got %d", len(plans))
	}
	if plans[0].Name != "free" {
		t.Errorf("expected first plan %q, got %q", "free", plans[0].Name)
	}
	if plans[1].PriceMonthly != 999 {
		t.Errorf("expected second plan price 999, got %d", plans[1].PriceMonthly)
	}
}

func TestListPlans_HTTPError(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"forbidden"}`))
	})
	defer server.Close()

	_, err := client.ListPlans(context.Background())
	if err == nil {
		t.Fatal("expected error for 403, got nil")
	}
}

func TestListPlans_InvalidJSON(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<<invalid>>`))
	})
	defer server.Close()

	_, err := client.ListPlans(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestTriggerTransfer(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/zones/7/transfer" {
			t.Errorf("expected path /zones/7/transfer, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{}`))
	})
	defer server.Close()

	err := client.TriggerTransfer(context.Background(), 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTriggerTransfer_Error(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error":"transfer already in progress"}`))
	})
	defer server.Close()

	err := client.TriggerTransfer(context.Background(), 7)
	if err == nil {
		t.Fatal("expected error for 409, got nil")
	}
}

func TestDoRequest_ConnectionError(t *testing.T) {
	// Create a server and immediately close it to simulate connection failure.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	serverURL := server.URL
	server.Close()

	client := NewClient(serverURL, "key")
	_, err := client.ListZones(context.Background())
	if err == nil {
		t.Fatal("expected error for closed server, got nil")
	}
}
