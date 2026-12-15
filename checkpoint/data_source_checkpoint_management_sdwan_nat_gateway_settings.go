package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceManagementSdwanNatGatewaySettings() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceManagementSdwanNatGatewaySettingsRead,
		Schema: map[string]*schema.Schema{
			"gateway": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "UID or name of the gateway object.",
			},
			"sdwan_nat": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "UID or name of the parent SD-WAN NAT object.",
			},
			"overlay": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "NAT decision for overlay traffic.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"nat_action": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "NAT action type.",
						},
						"ipv4_address": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "IPv4 address or range for NAT translation.",
						},
						"ipv6_address": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "IPv6 address or range for NAT translation.",
						},
					},
				},
			},
			"wan_links": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "NAT decision per WAN Link.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"identifier": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "WAN Link name.",
						},
						"nat_action": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "NAT action type.",
						},
						"ipv4_address": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "IPv4 address or range for NAT translation.",
						},
						"ipv6_address": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "IPv6 address or range for NAT translation.",
						},
					},
				},
			},
			"uid": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Object unique identifier.",
			},
		},
	}
}

func dataSourceManagementSdwanNatGatewaySettingsRead(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{}

	if v, ok := d.GetOk("gateway"); ok {
		payload["gateway"] = v.(string)
	}

	if v, ok := d.GetOk("sdwan_nat"); ok {
		payload["sdwan-nat"] = v.(string)
	}

	showSdwanNatGatewaySettingsRes, err := client.ApiCall("show-sdwan-nat-gateway-settings", payload, client.GetSessionID(), true, false)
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

	if v := sdwanNatGatewaySettings["uid"]; v != nil {
		d.SetId(v.(string))
	}

	if v := sdwanNatGatewaySettings["gateway"]; v != nil {
		_ = d.Set("gateway", v.(map[string]interface{})["name"].(string))
	}

	if v := sdwanNatGatewaySettings["sdwan-nat"]; v != nil {
		_ = d.Set("sdwan_nat", v.(map[string]interface{})["name"].(string))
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

		if len(wanLinksList) > 0 {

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
		}
	} else {
		_ = d.Set("wan_links", nil)
	}

	if v := sdwanNatGatewaySettings["uid"]; v != nil {
		_ = d.Set("uid", v)
	}

	return nil

}
