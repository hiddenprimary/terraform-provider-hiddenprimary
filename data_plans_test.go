package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestDataSourcePlans_Schema(t *testing.T) {
	ds := dataSourcePlans()

	plansSchema, ok := ds.Schema["plans"]
	if !ok {
		t.Fatal("schema missing field \"plans\"")
	}
	if plansSchema.Type != schema.TypeList {
		t.Errorf("expected plans Type=TypeList, got %v", plansSchema.Type)
	}
	if !plansSchema.Computed {
		t.Error("expected plans to be Computed")
	}

	// Verify nested element schema.
	elemResource, ok := plansSchema.Elem.(*schema.Resource)
	if !ok {
		t.Fatal("expected plans Elem to be *schema.Resource")
	}

	nestedFields := []struct {
		field string
		typ   schema.ValueType
	}{
		{"id", schema.TypeInt},
		{"name", schema.TypeString},
		{"max_zones", schema.TypeInt},
		{"price_monthly", schema.TypeInt},
	}

	for _, tc := range nestedFields {
		t.Run("nested_"+tc.field, func(t *testing.T) {
			s, ok := elemResource.Schema[tc.field]
			if !ok {
				t.Fatalf("nested schema missing field %q", tc.field)
			}
			if s.Type != tc.typ {
				t.Errorf("field %q: expected Type=%v, got %v", tc.field, tc.typ, s.Type)
			}
			if !s.Computed {
				t.Errorf("field %q: expected Computed=true", tc.field)
			}
		})
	}
}

func TestDataSourcePlans_Read(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/billing/plans" {
			t.Errorf("expected path /billing/plans, got %s", r.URL.Path)
		}
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}

		resp := struct {
			Data []Plan `json:"data"`
		}{
			Data: []Plan{
				{ID: 1, Name: "free", MaxZones: 1, PriceMonthly: 0},
				{ID: 2, Name: "starter", MaxZones: 10, PriceMonthly: 500},
				{ID: 3, Name: "pro", MaxZones: 100, PriceMonthly: 2000},
			},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	ds := dataSourcePlans()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{})

	diags := dataSourcePlansRead(context.Background(), d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}

	// The ID is set to the count of plans.
	if d.Id() != "3" {
		t.Errorf("expected ID %q, got %q", "3", d.Id())
	}

	plans := d.Get("plans").([]interface{})
	if len(plans) != 3 {
		t.Fatalf("expected 3 plans, got %d", len(plans))
	}

	first := plans[0].(map[string]interface{})
	if first["name"] != "free" {
		t.Errorf("expected first plan name %q, got %q", "free", first["name"])
	}
	if first["max_zones"] != 1 {
		t.Errorf("expected first plan max_zones 1, got %v", first["max_zones"])
	}
	if first["price_monthly"] != 0 {
		t.Errorf("expected first plan price_monthly 0, got %v", first["price_monthly"])
	}

	third := plans[2].(map[string]interface{})
	if third["name"] != "pro" {
		t.Errorf("expected third plan name %q, got %q", "pro", third["name"])
	}
	if third["max_zones"] != 100 {
		t.Errorf("expected third plan max_zones 100, got %v", third["max_zones"])
	}
}

func TestDataSourcePlans_ReadEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	ds := dataSourcePlans()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{})

	diags := dataSourcePlansRead(context.Background(), d, client)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}

	if d.Id() != "0" {
		t.Errorf("expected ID %q for empty plans, got %q", "0", d.Id())
	}

	plans := d.Get("plans").([]interface{})
	if len(plans) != 0 {
		t.Errorf("expected 0 plans, got %d", len(plans))
	}
}

func TestDataSourcePlans_ReadAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "bad-key")

	ds := dataSourcePlans()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{})

	diags := dataSourcePlansRead(context.Background(), d, client)
	if !diags.HasError() {
		t.Fatal("expected error on API failure, got nil")
	}
}
