package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceManagementSdwanQos() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceManagementSdwanQosRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Object name.",
			},
			"uid": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Object unique identifier.",
			},
			"priority": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Priority assigned to network traffic.",
			},
			"bandwidth_guarantee": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Minimum guaranteed bandwidth configuration.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Bandwidth configuration is enabled.",
						},
						"unit": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Bandwidth unit type.",
						},
						"value": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps.",
						},
					},
				},
			},
			"bandwidth_limit": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Maximum bandwidth allocation configuration.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Bandwidth configuration is enabled.",
						},
						"unit": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Bandwidth unit type.",
						},
						"value": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps.",
						},
					},
				},
			},
			"dscp_tagging": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "DSCP tagging configuration with DSCP Traffic Class object details.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "DSCP tagging is enabled.",
						},
						"dscp": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "DSCP Traffic Class object name.",
						},
					},
				},
			},
			"color": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Color of the object. Should be one of existing colors.",
			},
			"comments": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Comments string.",
			},
			"icon": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Object icon.",
			},
			"tags": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
	}
}

func dataSourceManagementSdwanQosRead(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{}

	if v, ok := d.GetOk("name"); ok {
		payload["name"] = v.(string)
	} else if v, ok := d.GetOk("uid"); ok {
		payload["uid"] = v.(string)
	} else {
		return fmt.Errorf("Either name or uid must be specified")
	}

	showSdwanQosRes, err := client.ApiCall("show-sdwan-qos", payload, client.GetSessionID(), true, false)
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showSdwanQosRes.Success {
		if objectNotFound(showSdwanQosRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showSdwanQosRes.ErrorMsg)
	}

	sdwanQos := showSdwanQosRes.GetData()

	log.Println("Read SdwanQos - Show JSON = ", sdwanQos)

	if v := sdwanQos["uid"]; v != nil {
		d.SetId(v.(string))
	}

	if v := sdwanQos["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if v := sdwanQos["priority"]; v != nil {
		_ = d.Set("priority", v)
	}

	if sdwanQos["bandwidth-guarantee"] != nil {

		bandwidthGuaranteeMap := sdwanQos["bandwidth-guarantee"].(map[string]interface{})

		bandwidthGuaranteeMapToReturn := make(map[string]interface{})

		if v := bandwidthGuaranteeMap["enabled"]; v != nil {
			bandwidthGuaranteeMapToReturn["enabled"] = v
		}
		if v := bandwidthGuaranteeMap["unit"]; v != nil {
			bandwidthGuaranteeMapToReturn["unit"] = v
		}
		if v := bandwidthGuaranteeMap["value"]; v != nil {
			bandwidthGuaranteeMapToReturn["value"] = v
		}

		_ = d.Set("bandwidth_guarantee", []interface{}{bandwidthGuaranteeMapToReturn})

	} else {
		_ = d.Set("bandwidth_guarantee", nil)
	}

	if sdwanQos["bandwidth-limit"] != nil {

		bandwidthLimitMap := sdwanQos["bandwidth-limit"].(map[string]interface{})

		bandwidthLimitMapToReturn := make(map[string]interface{})

		if v := bandwidthLimitMap["enabled"]; v != nil {
			bandwidthLimitMapToReturn["enabled"] = v
		}
		if v := bandwidthLimitMap["unit"]; v != nil {
			bandwidthLimitMapToReturn["unit"] = v
		}
		if v := bandwidthLimitMap["value"]; v != nil {
			bandwidthLimitMapToReturn["value"] = v
		}

		_ = d.Set("bandwidth_limit", []interface{}{bandwidthLimitMapToReturn})

	} else {
		_ = d.Set("bandwidth_limit", nil)
	}

	if sdwanQos["dscp-tagging"] != nil {

		dscpTaggingMap := sdwanQos["dscp-tagging"].(map[string]interface{})

		dscpTaggingMapToReturn := make(map[string]interface{})

		if v := dscpTaggingMap["enabled"]; v != nil {
			dscpTaggingMapToReturn["enabled"] = v
		}
		if v := dscpTaggingMap["dscp"]; v != nil {
			dscpTaggingMapToReturn["dscp"] = v.(map[string]interface{})["name"]
		}

		_ = d.Set("dscp_tagging", []interface{}{dscpTaggingMapToReturn})

	} else {
		_ = d.Set("dscp_tagging", nil)
	}

	if v := sdwanQos["color"]; v != nil {
		_ = d.Set("color", v)
	}

	if v := sdwanQos["comments"]; v != nil {
		_ = d.Set("comments", v)
	}

	if v := sdwanQos["icon"]; v != nil {
		_ = d.Set("icon", v)
	}

	if sdwanQos["tags"] != nil {
		tagsJson, ok := sdwanQos["tags"].([]interface{})
		if ok {
			tagsIds := make([]string, 0)
			if len(tagsJson) > 0 {
				for _, tags := range tagsJson {
					tags := tags.(map[string]interface{})
					tagsIds = append(tagsIds, tags["name"].(string))
				}
			}
			_ = d.Set("tags", tagsIds)
		}
	} else {
		_ = d.Set("tags", nil)
	}

	if v := sdwanQos["uid"]; v != nil {
		_ = d.Set("uid", v)
	}

	return nil

}
