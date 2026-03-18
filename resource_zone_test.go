package main

import (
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
