package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestDataSourceZone_Schema(t *testing.T) {
	ds := dataSourceZone()

	tests := []struct {
		field    string
		typ      schema.ValueType
		required bool
		computed bool
	}{
		{"name", schema.TypeString, true, false},
		{"status", schema.TypeString, false, true},
		{"serial", schema.TypeInt, false, true},
		{"dnssec_mode", schema.TypeString, false, true},
		{"transfer_method", schema.TypeString, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.field, func(t *testing.T) {
			s, ok := ds.Schema[tc.field]
			if !ok {
				t.Fatalf("schema missing field %q", tc.field)
			}
			if s.Type != tc.typ {
				t.Errorf("field %q: expected Type=%v, got %v", tc.field, tc.typ, s.Type)
			}
			if s.Required != tc.required {
				t.Errorf("field %q: expected Required=%v, got %v", tc.field, tc.required, s.Required)
			}
			if s.Computed != tc.computed {
				t.Errorf("field %q: expected Computed=%v, got %v", tc.field, tc.computed, s.Computed)
			}
		})
	}
}

func TestDataSourceZone_ReadFound(t *testing.T) {
	serial := int64(2024060101)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/zones" {
			t.Errorf("expected path /zones, got %s", r.URL.Path)
		}
		resp := struct {
			Data []Zone `json:"data"`
		}{
			Data: []Zone{
				{
					ID:             10,
					Name:           "other.ch",
					Status:         "active",
					Serial:         &serial,
					DNSSECMode:     "off",
					TransferMethod: "axfr",
				},
				{
					ID:             20,
					Name:           "target.ch",
					Status:         "active",
					Serial:         &serial,
					DNSSECMode:     "managed",
					TransferMethod: "ixfr",
				},
			},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	ds := dataSourceZone()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"name": "target.ch",
	})

	diags := dataSourceZoneRead(nil, d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}

	if d.Id() != "20" {
		t.Errorf("expected ID %q, got %q", "20", d.Id())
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
	if d.Get("serial").(int) != 2024060101 {
		t.Errorf("expected serial 2024060101, got %v", d.Get("serial"))
	}
}

func TestDataSourceZone_ReadNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data":[{"id":1,"name":"other.ch","status":"active","dnssec_mode":"off","transfer_method":"axfr"}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	ds := dataSourceZone()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"name": "missing.ch",
	})

	diags := dataSourceZoneRead(nil, d, client)
	if !diags.HasError() {
		t.Fatal("expected error when zone not found, got nil")
	}
}

func TestDataSourceZone_ReadAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"server error"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	ds := dataSourceZone()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"name": "test.ch",
	})

	diags := dataSourceZoneRead(nil, d, client)
	if !diags.HasError() {
		t.Fatal("expected error on API failure, got nil")
	}
}

func TestDataSourceZone_ReadNilSerial(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := struct {
			Data []Zone `json:"data"`
		}{
			Data: []Zone{
				{
					ID:             5,
					Name:           "nullserial.ch",
					Status:         "pending",
					Serial:         nil,
					DNSSECMode:     "off",
					TransferMethod: "axfr",
				},
			},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	ds := dataSourceZone()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"name": "nullserial.ch",
	})

	diags := dataSourceZoneRead(nil, d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}

	if d.Get("serial").(int) != 0 {
		t.Errorf("expected serial 0 for nil, got %v", d.Get("serial"))
	}
}
