package main

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourcePlans() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"plans": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Resource{},
			},
		},
	}
}
