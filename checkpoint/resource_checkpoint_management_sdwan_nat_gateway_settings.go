package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceManagementSdwanNatGatewaySettings() *schema.Resource {
	return &schema.Resource{
		Create: createManagementSdwanNatGatewaySettings,
		Read:   readManagementSdwanNatGatewaySettings,
		Update: updateManagementSdwanNatGatewaySettings,
		Delete: deleteManagementSdwanNatGatewaySettings,
		Schema: map[string]*schema.Schema{
			"gateway": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "UID or name of the gateway object.",
			},
			"sdwan_nat": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "UID or name of the parent SD-WAN NAT object.",
			},
			"overlay": {
				Type:        schema.TypeList,
				Required:    true,
				Description: "NAT decision for overlay traffic.",
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"nat_action": {
							Type:        schema.TypeString,
							Optional:    true,
							Computed:    true,
							Description: "NAT action type.",
						},
						"ipv4_address": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "IPv4 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (192.168.1.10) or a range (192.168.1.10-192.168.1.20).",
						},
						"ipv6_address": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "IPv6 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (2001:DB8::1) or a range (2001:DB8::1-2001:DB8::FFFF).",
						},
					},
				},
			},
			"wan_links": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "NAT decision per WAN Link.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"identifier": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "WAN-Link identified by the name or UID.",
						},
						"nat_action": {
							Type:        schema.TypeString,
							Optional:    true,
							Computed:    true,
							Description: "NAT action type.",
						},
						"ipv4_address": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "IPv4 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (192.168.1.10) or a range (192.168.1.10-192.168.1.20).",
						},
						"ipv6_address": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "IPv6 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (2001:DB8::1) or a range (2001:DB8::1-2001:DB8::FFFF).",
						},
					},
				},
			},
			"ignore_warnings": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Apply changes ignoring warnings.",
				Default:     false,
			},
			"ignore_errors": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored.",
				Default:     false,
			},
		},
	}
}

func createManagementSdwanNatGatewaySettings(d *schema.ResourceData, m interface{}) error {
	client := m.(*checkpoint.ApiClient)

	sdwanNatGatewaySettings := make(map[string]interface{})

	sdwanNatGatewaySettings["gateway"] = d.Get("gateway").(string)
	sdwanNatGatewaySettings["sdwan-nat"] = d.Get("sdwan_nat").(string)

	if _, ok := d.GetOk("overlay"); ok {
		overlayPayload := make(map[string]interface{})

		if v, ok := d.GetOk("overlay.0.nat_action"); ok {
			overlayPayload["nat-action"] = v.(string)
		}
		if v, ok := d.GetOk("overlay.0.ipv4_address"); ok {
			overlayPayload["ipv4-address"] = v.(string)
		}
		if v, ok := d.GetOk("overlay.0.ipv6_address"); ok {
			overlayPayload["ipv6-address"] = v.(string)
		}
		sdwanNatGatewaySettings["overlay"] = overlayPayload
	}

	if v, ok := d.GetOk("wan_links"); ok {

		wanLinksList := v.([]interface{})

		wanLinksPayload := make([]interface{}, 0, len(wanLinksList))

		for i := range wanLinksList {

			wanLink := wanLinksList[i].(map[string]interface{})

			wanLinkPayload := make(map[string]interface{})

			if v := wanLink["identifier"].(string); v != "" {
				wanLinkPayload["identifier"] = v
			}
			if v := wanLink["nat_action"].(string); v != "" {
				wanLinkPayload["nat-action"] = v
			}
			if v := wanLink["ipv4_address"].(string); v != "" {
				wanLinkPayload["ipv4-address"] = v
			}
			if v := wanLink["ipv6_address"].(string); v != "" {
				wanLinkPayload["ipv6-address"] = v
			}

			wanLinksPayload = append(wanLinksPayload, wanLinkPayload)
		}
		sdwanNatGatewaySettings["wan-links"] = wanLinksPayload
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanNatGatewaySettings["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanNatGatewaySettings["ignore-errors"] = v.(bool)
	}

	log.Println("Create SdwanNatGatewaySettings - Map = ", sdwanNatGatewaySettings)

	addSdwanNatGatewaySettingsRes, err := client.ApiCall("add-sdwan-nat-gateway-settings", sdwanNatGatewaySettings, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !addSdwanNatGatewaySettingsRes.Success {
		if addSdwanNatGatewaySettingsRes.ErrorMsg != "" {
			return fmt.Errorf(addSdwanNatGatewaySettingsRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	d.SetId(addSdwanNatGatewaySettingsRes.GetData()["uid"].(string))

	return readManagementSdwanNatGatewaySettings(d, m)
}

func readManagementSdwanNatGatewaySettings(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{
		"gateway":   d.Get("gateway").(string),
		"sdwan-nat": d.Get("sdwan_nat").(string),
	}

	showSdwanNatGatewaySettingsRes, err := client.ApiCall("show-sdwan-nat-gateway-settings", payload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showSdwanNatGatewaySettingsRes.Success {
		if objectNotFound(showSdwanNatGatewaySettingsRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showSdwanNatGatewaySettingsRes.ErrorMsg)
	}

	sdwanNatGatewaySettings := showSdwanNatGatewaySettingsRes.GetData()

	log.Println("Read SdwanNatGatewaySettings - Show JSON = ", sdwanNatGatewaySettings)

	if v := sdwanNatGatewaySettings["gateway"]; v != nil {
		_ = d.Set("gateway", v.(map[string]interface{})["name"])
	}

	if v := sdwanNatGatewaySettings["sdwan-nat"]; v != nil {
		_ = d.Set("sdwan_nat", v.(map[string]interface{})["name"])
	}

	if sdwanNatGatewaySettings["overlay"] != nil {

		overlayMap := sdwanNatGatewaySettings["overlay"].(map[string]interface{})

		overlayMapToReturn := make(map[string]interface{})

		if v := overlayMap["nat-action"]; v != nil {
			overlayMapToReturn["nat_action"] = v
		}
		if v := overlayMap["ipv4-address"]; v != nil {
			overlayMapToReturn["ipv4_address"] = v
		}
		if v := overlayMap["ipv6-address"]; v != nil {
			overlayMapToReturn["ipv6_address"] = v
		}
		_ = d.Set("overlay", []interface{}{overlayMapToReturn})

	} else {
		_ = d.Set("overlay", nil)
	}

	if sdwanNatGatewaySettings["wan-links"] != nil {

		wanLinksList := sdwanNatGatewaySettings["wan-links"].([]interface{})

		var wanLinksListToReturn []map[string]interface{}

		for i := range wanLinksList {

			wanLinksMap := wanLinksList[i].(map[string]interface{})

			wanLinksMapToAdd := make(map[string]interface{})

			if v := wanLinksMap["identifier"]; v != nil {
				wanLinksMapToAdd["identifier"] = v.(map[string]interface{})["name"]
			}
			if v := wanLinksMap["nat-action"]; v != nil {
				wanLinksMapToAdd["nat_action"] = v
			}
			if v := wanLinksMap["ipv4-address"]; v != nil {
				wanLinksMapToAdd["ipv4_address"] = v
			}
			if v := wanLinksMap["ipv6-address"]; v != nil {
				wanLinksMapToAdd["ipv6_address"] = v
			}

			wanLinksListToReturn = append(wanLinksListToReturn, wanLinksMapToAdd)
		}

		_ = d.Set("wan_links", wanLinksListToReturn)

	} else {
		_ = d.Set("wan_links", nil)
	}

	return nil

}

func updateManagementSdwanNatGatewaySettings(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)
	sdwanNatGatewaySettings := make(map[string]interface{})

	sdwanNatGatewaySettings["gateway"] = d.Get("gateway").(string)
	sdwanNatGatewaySettings["sdwan-nat"] = d.Get("sdwan_nat").(string)

	if d.HasChange("overlay") {

		if _, ok := d.GetOk("overlay"); ok {

			overlayPayload := make(map[string]interface{})

			if v, ok := d.GetOk("overlay.0.nat_action"); ok {
				overlayPayload["nat-action"] = v.(string)
			}
			if v, ok := d.GetOk("overlay.0.ipv4_address"); ok {
				overlayPayload["ipv4-address"] = v.(string)
			}
			if v, ok := d.GetOk("overlay.0.ipv6_address"); ok {
				overlayPayload["ipv6-address"] = v.(string)
			}
			sdwanNatGatewaySettings["overlay"] = overlayPayload
		}
	}

	if d.HasChange("wan_links") {

		wanLinksList := d.Get("wan_links").([]interface{})

		wanLinksPayload := make([]interface{}, 0, len(wanLinksList))

		for i := range wanLinksList {

			wanLink := wanLinksList[i].(map[string]interface{})

			wanLinkPayload := make(map[string]interface{})

			if v := wanLink["identifier"].(string); v != "" {
				wanLinkPayload["identifier"] = v
			}
			if v := wanLink["nat_action"].(string); v != "" {
				wanLinkPayload["nat-action"] = v
			}
			if v := wanLink["ipv4_address"].(string); v != "" {
				wanLinkPayload["ipv4-address"] = v
			}
			if v := wanLink["ipv6_address"].(string); v != "" {
				wanLinkPayload["ipv6-address"] = v
			}

			wanLinksPayload = append(wanLinksPayload, wanLinkPayload)
		}
		sdwanNatGatewaySettings["wan-links"] = wanLinksPayload
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanNatGatewaySettings["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanNatGatewaySettings["ignore-errors"] = v.(bool)
	}

	log.Println("Update SdwanNatGatewaySettings - Map = ", sdwanNatGatewaySettings)

	updateSdwanNatGatewaySettingsRes, err := client.ApiCall("set-sdwan-nat-gateway-settings", sdwanNatGatewaySettings, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !updateSdwanNatGatewaySettingsRes.Success {
		if updateSdwanNatGatewaySettingsRes.ErrorMsg != "" {
			return fmt.Errorf(updateSdwanNatGatewaySettingsRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	return readManagementSdwanNatGatewaySettings(d, m)
}

func deleteManagementSdwanNatGatewaySettings(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	sdwanNatGatewaySettingsPayload := map[string]interface{}{
		"gateway":   d.Get("gateway").(string),
		"sdwan-nat": d.Get("sdwan_nat").(string),
	}

	log.Println("Delete SdwanNatGatewaySettings")

	deleteSdwanNatGatewaySettingsRes, err := client.ApiCall("delete-sdwan-nat-gateway-settings", sdwanNatGatewaySettingsPayload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !deleteSdwanNatGatewaySettingsRes.Success {
		if deleteSdwanNatGatewaySettingsRes.ErrorMsg != "" {
			return fmt.Errorf(deleteSdwanNatGatewaySettingsRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}
	d.SetId("")

	return nil
}
