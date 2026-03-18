package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceZone() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceZoneCreate,
		ReadContext:   resourceZoneRead,
		UpdateContext: resourceZoneUpdate,
		DeleteContext: resourceZoneDelete,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The domain name of the zone (e.g. example.com).",
			},
			"primary_ips": {
				Type:        schema.TypeList,
				Required:    true,
				Description: "List of primary DNS server IP addresses.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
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
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

func resourceZoneCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)

	name := d.Get("name").(string)
	primaryIPsRaw := d.Get("primary_ips").([]interface{})
	primaryIPs := make([]string, len(primaryIPsRaw))
	for i, v := range primaryIPsRaw {
		primaryIPs[i] = v.(string)
	}

	zone, err := client.CreateZone(name, primaryIPs)
	if err != nil {
		return diag.FromErr(fmt.Errorf("error creating zone %q: %w", name, err))
	}

	d.SetId(strconv.FormatInt(zone.ID, 10))

	return resourceZoneRead(ctx, d, meta)
}

func resourceZoneRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)

	id, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		return diag.FromErr(fmt.Errorf("invalid zone ID %q: %w", d.Id(), err))
	}

	zone, err := client.GetZone(id)
	if err != nil {
		// If the zone is not found, remove it from state
		d.SetId("")
		return nil
	}

	d.Set("name", zone.Name)
	d.Set("status", zone.Status)
	d.Set("dnssec_mode", zone.DNSSECMode)
	d.Set("transfer_method", zone.TransferMethod)

	if zone.Serial != nil {
		d.Set("serial", int(*zone.Serial))
	} else {
		d.Set("serial", 0)
	}

	if zone.PrimaryIPs != nil {
		d.Set("primary_ips", zone.PrimaryIPs)
	}

	return nil
}

func resourceZoneUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)

	id, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		return diag.FromErr(fmt.Errorf("invalid zone ID %q: %w", d.Id(), err))
	}

	if d.HasChange("primary_ips") {
		primaryIPsRaw := d.Get("primary_ips").([]interface{})
		primaryIPs := make([]string, len(primaryIPsRaw))
		for i, v := range primaryIPsRaw {
			primaryIPs[i] = v.(string)
		}

		if err := client.UpdateZone(id, primaryIPs); err != nil {
			return diag.FromErr(fmt.Errorf("error updating zone %d: %w", id, err))
		}
	}

	return resourceZoneRead(ctx, d, meta)
}

func resourceZoneDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)

	id, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		return diag.FromErr(fmt.Errorf("invalid zone ID %q: %w", d.Id(), err))
	}

	if err := client.DeleteZone(id); err != nil {
		return diag.FromErr(fmt.Errorf("error deleting zone %d: %w", id, err))
	}

	d.SetId("")
	return nil
}
