package main

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestProvider_InternalValidation(t *testing.T) {
	p := Provider()
	if err := p.InternalValidate(); err != nil {
		t.Fatalf("provider internal validation failed: %v", err)
	}
}

func TestProvider_SchemaFields(t *testing.T) {
	p := Provider()

	// Neither is Required: both carry an EnvDefaultFunc, and a Required argument
	// must be present in the configuration, which would defeat setting them from
	// the environment. providerConfigure enforces the key instead.
	tests := []struct {
		field     string
		typ       schema.ValueType
		required  bool
		sensitive bool
	}{
		{"api_url", schema.TypeString, false, false},
		{"api_key", schema.TypeString, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.field, func(t *testing.T) {
			s, ok := p.Schema[tc.field]
			if !ok {
				t.Fatalf("schema missing field %q", tc.field)
			}
			if s.Type != tc.typ {
				t.Errorf("field %q: expected Type=%v, got %v", tc.field, tc.typ, s.Type)
			}
			if s.Required != tc.required {
				t.Errorf("field %q: expected Required=%v, got %v", tc.field, tc.required, s.Required)
			}
			if s.Sensitive != tc.sensitive {
				t.Errorf("field %q: expected Sensitive=%v, got %v", tc.field, tc.sensitive, s.Sensitive)
			}
		})
	}
}

// The default pointed at https://api.hiddenprimary.ch/v1 — a host that does not
// exist. Anyone who left api_url unset got a DNS failure, and the guide and the
// README each named a third address. The API is served from the apex.
func TestProvider_ApiUrlDefaultsToTheHostThatServesTheAPI(t *testing.T) {
	p := Provider()
	s := p.Schema["api_url"]
	if s.DefaultFunc == nil {
		t.Fatal("expected api_url to have a DefaultFunc")
	}
	v, err := s.DefaultFunc()
	if err != nil {
		t.Fatalf("DefaultFunc: %v", err)
	}
	if v != "https://hiddenprimary.ch/v1" {
		t.Errorf("api_url default = %v, want https://hiddenprimary.ch/v1", v)
	}
}

// Without a key every call would 401 with nothing explaining why. The env var
// alone must be enough, so the check cannot live in the schema.
func TestProviderConfigureRejectsAMissingAPIKey(t *testing.T) {
	t.Setenv("HIDDENPRIMARY_API_KEY", "")

	p := Provider()
	d := schema.TestResourceDataRaw(t, p.Schema, map[string]interface{}{
		"api_url": "https://hiddenprimary.ch/v1",
	})

	meta, diags := providerConfigure(context.Background(), d)
	if !diags.HasError() {
		t.Fatal("configuring without an API key succeeded")
	}
	if meta != nil {
		t.Errorf("a client was returned anyway: %#v", meta)
	}
	if !strings.Contains(diags[0].Detail, "HIDDENPRIMARY_API_KEY") {
		t.Errorf("the error does not say how to fix it: %q", diags[0].Detail)
	}
}

func TestProvider_ApiKeyNoDefault(t *testing.T) {
	p := Provider()
	s := p.Schema["api_key"]
	// api_key uses EnvDefaultFunc with nil default, so DefaultFunc is set
	// but calling it without the env var should return nil
	if s.DefaultFunc == nil {
		t.Fatal("expected api_key to have a DefaultFunc (for env var support)")
	}
}

func TestProvider_RegisteredResources(t *testing.T) {
	p := Provider()

	expectedResources := []string{"hiddenprimary_zone"}
	for _, name := range expectedResources {
		if _, ok := p.ResourcesMap[name]; !ok {
			t.Errorf("missing resource %q", name)
		}
	}
}

func TestProvider_RegisteredDataSources(t *testing.T) {
	p := Provider()

	expectedDataSources := []string{"hiddenprimary_zone", "hiddenprimary_plans"}
	for _, name := range expectedDataSources {
		if _, ok := p.DataSourcesMap[name]; !ok {
			t.Errorf("missing data source %q", name)
		}
	}
}

func TestProviderConfigure(t *testing.T) {
	// Test that providerConfigure returns a *Client with the correct fields.
	raw := map[string]interface{}{
		"api_url": "https://api.example.com/v1",
		"api_key": "test-key-123",
	}

	p := Provider()
	d := schema.TestResourceDataRaw(t, p.Schema, raw)

	meta, diags := providerConfigure(nil, d)
	if diags.HasError() {
		t.Fatalf("providerConfigure failed: %v", diags)
	}

	client, ok := meta.(*Client)
	if !ok {
		t.Fatalf("expected meta to be *Client, got %T", meta)
	}
	if client.BaseURL != "https://api.example.com/v1" {
		t.Errorf("expected BaseURL %q, got %q", "https://api.example.com/v1", client.BaseURL)
	}
	if client.APIKey != "test-key-123" {
		t.Errorf("expected APIKey %q, got %q", "test-key-123", client.APIKey)
	}
}
