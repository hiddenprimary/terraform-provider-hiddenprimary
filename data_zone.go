package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceZone() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceZoneRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The domain name of the zone to look up.",
			},
			"status": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The current status of the zone.",
			},
			"serial": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "The SOA serial number of the zone.",
			},
			"dnssec_mode": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The DNSSEC mode of the zone.",
			},
			"transfer_method": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The transfer method used for the zone.",
			},
		},
	}
}

func dataSourceZoneRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)

	name := d.Get("name").(string)

	zones, err := client.ListZones()
	if err != nil {
		return diag.FromErr(fmt.Errorf("error listing zones: %w", err))
	}

	for _, zone := range zones {
		if zone.Name == name {
			d.SetId(strconv.FormatInt(zone.ID, 10))
			d.Set("name", zone.Name)
			d.Set("status", zone.Status)
			d.Set("dnssec_mode", zone.DNSSECMode)
			d.Set("transfer_method", zone.TransferMethod)

			if zone.Serial != nil {
				d.Set("serial", int(*zone.Serial))
			} else {
				d.Set("serial", 0)
			}

			return nil
		}
	}

	return diag.FromErr(fmt.Errorf("zone with name %q not found", name))
}
