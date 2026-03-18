package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Provider returns the hiddenprimary Terraform provider.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_url": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("HIDDENPRIMARY_API_URL", "https://api.hiddenprimary.ch/v1"),
				Description: "The base URL of the hiddenprimary.ch API.",
			},
			"api_key": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("HIDDENPRIMARY_API_KEY", nil),
				Description: "The API key for authenticating with the hiddenprimary.ch API.",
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

	client := NewClient(apiURL, apiKey)

	return client, nil
}
