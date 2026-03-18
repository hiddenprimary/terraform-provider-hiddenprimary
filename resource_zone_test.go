package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestResourceZoneSchema(t *testing.T) {
	r := resourceZone()

	tests := []struct {
		field    string
		required bool
		computed bool
		forceNew bool
		typ      schema.ValueType
	}{
		{"name", true, false, true, schema.TypeString},
		{"primary_ips", true, false, false, schema.TypeList},
		{"status", false, true, false, schema.TypeString},
		{"serial", false, true, false, schema.TypeInt},
		{"dnssec_mode", false, true, false, schema.TypeString},
		{"transfer_method", false, true, false, schema.TypeString},
	}

	for _, tc := range tests {
		t.Run(tc.field, func(t *testing.T) {
			s, ok := r.Schema[tc.field]
			if !ok {
				t.Fatalf("schema missing field %q", tc.field)
			}
			if s.Required != tc.required {
				t.Errorf("field %q: expected Required=%v, got %v", tc.field, tc.required, s.Required)
			}
			if s.Computed != tc.computed {
				t.Errorf("field %q: expected Computed=%v, got %v", tc.field, tc.computed, s.Computed)
			}
			if s.ForceNew != tc.forceNew {
				t.Errorf("field %q: expected ForceNew=%v, got %v", tc.field, tc.forceNew, s.ForceNew)
			}
			if s.Type != tc.typ {
				t.Errorf("field %q: expected Type=%v, got %v", tc.field, tc.typ, s.Type)
			}
		})
	}
}

func TestProviderSchema(t *testing.T) {
	p := Provider()

	if err := p.InternalValidate(); err != nil {
		t.Fatalf("provider schema validation failed: %v", err)
	}

	if _, ok := p.ResourcesMap["hiddenprimary_zone"]; !ok {
		t.Error("missing resource hiddenprimary_zone")
	}
	if _, ok := p.DataSourcesMap["hiddenprimary_zone"]; !ok {
		t.Error("missing data source hiddenprimary_zone")
	}
	if _, ok := p.DataSourcesMap["hiddenprimary_plans"]; !ok {
		t.Error("missing data source hiddenprimary_plans")
	}
}

func TestResourceZone_Create(t *testing.T) {
	serial := int64(2024060101)
	var createCalled bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Path == "/zones" {
			createCalled = true
			var payload map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("failed to decode request body: %v", err)
			}
			if payload["name"] != "newzone.ch" {
				t.Errorf("expected name %q, got %v", "newzone.ch", payload["name"])
			}
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(Zone{
				ID:             99,
				Name:           "newzone.ch",
				Status:         "pending",
				Serial:         &serial,
				DNSSECMode:     "off",
				TransferMethod: "axfr",
				PrimaryIPs:     []string{"10.0.0.1"},
			})
			return
		}
		// resourceZoneCreate calls resourceZoneRead after creating
		if r.Method == "GET" {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(Zone{
				ID:             99,
				Name:           "newzone.ch",
				Status:         "pending",
				Serial:         &serial,
				DNSSECMode:     "off",
				TransferMethod: "axfr",
				PrimaryIPs:     []string{"10.0.0.1"},
			})
			return
		}
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")

	res := resourceZone()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "newzone.ch",
		"primary_ips": []interface{}{"10.0.0.1"},
	})

	diags := resourceZoneCreate(nil, d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if !createCalled {
		t.Error("expected POST /zones to be called")
	}
	if d.Id() != "99" {
		t.Errorf("expected ID %q, got %q", "99", d.Id())
	}
	if d.Get("name").(string) != "newzone.ch" {
		t.Errorf("expected name %q, got %q", "newzone.ch", d.Get("name"))
	}
	if d.Get("status").(string) != "pending" {
		t.Errorf("expected status %q, got %q", "pending", d.Get("status"))
	}
	if d.Get("dnssec_mode").(string) != "off" {
		t.Errorf("expected dnssec_mode %q, got %q", "off", d.Get("dnssec_mode"))
	}
	if d.Get("transfer_method").(string) != "axfr" {
		t.Errorf("expected transfer_method %q, got %q", "axfr", d.Get("transfer_method"))
	}
}

func TestResourceZone_Read(t *testing.T) {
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
			Name:           "read.ch",
			Status:         "active",
			Serial:         &serial,
			DNSSECMode:     "managed",
			TransferMethod: "ixfr",
			PrimaryIPs:     []string{"192.0.2.1", "192.0.2.2"},
		})
	})
	defer server.Close()

	res := resourceZone()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "read.ch",
		"primary_ips": []interface{}{},
	})
	d.SetId("42")

	diags := resourceZoneRead(nil, d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if d.Get("name").(string) != "read.ch" {
		t.Errorf("expected name %q, got %q", "read.ch", d.Get("name"))
	}
	if d.Get("status").(string) != "active" {
		t.Errorf("expected status %q, got %q", "active", d.Get("status"))
	}
	if d.Get("dnssec_mode").(string) != "managed" {
		t.Errorf("expected dnssec_mode %q, got %q", "managed", d.Get("dnssec_mode"))
	}
	if d.Get("transfer_method").(string) != "ixfr" {
		t.Errorf("expected transfer_method %q, got %q", "ixfr", d.Get("transfer_method"))
	}
	if d.Get("serial").(int) != 2024010101 {
		t.Errorf("expected serial 2024010101, got %v", d.Get("serial"))
	}
}

func TestResourceZone_Update(t *testing.T) {
	serial := int64(2024010101)
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "PUT" && r.URL.Path == "/zones/10":
			var payload map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("failed to decode request body: %v", err)
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{}`))
		case r.Method == "GET" && r.URL.Path == "/zones/10":
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(Zone{
				ID:             10,
				Name:           "update.ch",
				Status:         "active",
				Serial:         &serial,
				DNSSECMode:     "off",
				TransferMethod: "axfr",
				PrimaryIPs:     []string{"10.0.0.1", "10.0.0.2"},
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	defer server.Close()

	res := resourceZone()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "update.ch",
		"primary_ips": []interface{}{"10.0.0.1", "10.0.0.2"},
	})
	d.SetId("10")

	diags := resourceZoneUpdate(nil, d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
}

func TestResourceZone_Delete(t *testing.T) {
	var deleteCalled bool
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/zones/7" {
			t.Errorf("expected path /zones/7, got %s", r.URL.Path)
		}
		deleteCalled = true
		w.WriteHeader(http.StatusNoContent)
	})
	defer server.Close()

	res := resourceZone()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "delete.ch",
		"primary_ips": []interface{}{},
	})
	d.SetId("7")

	diags := resourceZoneDelete(nil, d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if !deleteCalled {
		t.Error("expected DELETE /zones/7 to be called")
	}
	if d.Id() != "" {
		t.Errorf("expected ID to be cleared after delete, got %q", d.Id())
	}
}

func TestResourceZone_Read_NotFound(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"zone not found"}`))
	})
	defer server.Close()

	res := resourceZone()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "missing.ch",
		"primary_ips": []interface{}{},
	})
	d.SetId("999")

	diags := resourceZoneRead(nil, d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	// When zone is not found, resourceZoneRead clears the ID to signal Terraform it was deleted.
	if d.Id() != "" {
		t.Errorf("expected ID to be cleared for 404, got %q", d.Id())
	}
}

func TestResourceZone_Create_Error(t *testing.T) {
	server, client := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal server error"}`))
	})
	defer server.Close()

	res := resourceZone()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "error.ch",
		"primary_ips": []interface{}{"10.0.0.1"},
	})

	diags := resourceZoneCreate(nil, d, client)
	if !diags.HasError() {
		t.Fatal("expected error for 500 response, got nil")
	}
}
