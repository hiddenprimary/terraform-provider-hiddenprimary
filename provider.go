package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// defaultAPIURL is the address that actually serves the API. The default used to
// be https://api.hiddenprimary.ch/v1, a host that does not exist, so anyone who
// left api_url unset failed on DNS.
const defaultAPIURL = "https://hiddenprimary.ch/v1"

// Provider returns the hiddenprimary Terraform provider.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			// Neither argument is Required: a Required argument must appear in the
			// configuration, which would make the environment variables useless.
			// providerConfigure enforces the key instead.
			"api_url": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("HIDDENPRIMARY_API_URL", defaultAPIURL),
				Description: "Base URL of the hiddenprimary.ch API. Defaults to " + defaultAPIURL + ". May also be set with the HIDDENPRIMARY_API_URL environment variable.",
			},
			"api_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("HIDDENPRIMARY_API_KEY", nil),
				Description: "API key for the hiddenprimary.ch API. May also be set with the HIDDENPRIMARY_API_KEY environment variable.",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"hiddenprimary_zone": resourceZone(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"hiddenprimary_zone":  dataSourceZone(),
			"hiddenprimary_plans": dataSourcePlans(),
		},
		ConfigureContextFunc: providerConfigure,
	}
}

func providerConfigure(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	apiURL := d.Get("api_url").(string)
	apiKey := d.Get("api_key").(string)

	// Without this every operation would fail as an unexplained 401.
	if apiKey == "" {
		return nil, diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "No API key configured",
			Detail: "Set api_key on the provider block, or the HIDDENPRIMARY_API_KEY environment variable. " +
				"Create a key in the portal under Account → API keys; it needs the zones:read and zones:write scopes.",
		}}
	}

	return NewClient(apiURL, apiKey), nil
}
