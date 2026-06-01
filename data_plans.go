package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourcePlans() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourcePlansRead,
		Schema: map[string]*schema.Schema{
			"plans": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of available billing plans.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "The plan ID.",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The plan name.",
						},
						"max_zones": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Maximum number of zones allowed.",
						},
						"price_monthly": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Monthly price in cents.",
						},
					},
				},
			},
		},
	}
}

func dataSourcePlansRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)

	plans, err := client.ListPlans(ctx)
	if err != nil {
		return diag.FromErr(fmt.Errorf("error listing plans: %w", err))
	}

	plansList := make([]map[string]interface{}, len(plans))
	for i, p := range plans {
		plansList[i] = map[string]interface{}{
			"id":            p.ID,
			"name":          p.Name,
			"max_zones":     p.MaxZones,
			"price_monthly": p.PriceMonthly,
		}
	}

	d.SetId(strconv.Itoa(len(plans)))
	d.Set("plans", plansList)

	return nil
}
