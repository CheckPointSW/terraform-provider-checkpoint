package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceManagementSdwanQos() *schema.Resource {
	return &schema.Resource{
		Create: createManagementSdwanQos,
		Read:   readManagementSdwanQos,
		Update: updateManagementSdwanQos,
		Delete: deleteManagementSdwanQos,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Object name.",
			},
			"priority": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Priority assigned to network traffic.",
				Default:     "medium",
			},
			"bandwidth_guarantee": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Minimum guaranteed bandwidth.",
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Enable bandwidth configuration.",
							Default:     false,
						},
						"unit": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Bandwidth unit type.",
							Default:     "percentage of total bandwidth",
						},
						"value": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps. Required when enabled is true.",
						},
					},
				},
			},
			"bandwidth_limit": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Maximum bandwidth allocation.",
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Enable bandwidth configuration.",
							Default:     false,
						},
						"unit": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Bandwidth unit type.",
							Default:     "percentage of total bandwidth",
						},
						"value": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps. Required when enabled is true.",
						},
					},
				},
			},
			"dscp_tagging": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "DSCP tagging configuration.",
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Enable dscp tagging.",
							Default:     false,
						},
						"dscp": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "UID or name of DSCP Traffic Class object. Required when enabled=true.",
						},
					},
				},
			},
			"color": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Color of the object. Should be one of existing colors.",
				Default:     "black",
			},
			"comments": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Comments string.",
			},
			"tags": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Collection of tag identifiers.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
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

func createManagementSdwanQos(d *schema.ResourceData, m interface{}) error {
	client := m.(*checkpoint.ApiClient)

	sdwanQos := make(map[string]interface{})

	if v, ok := d.GetOk("name"); ok {
		sdwanQos["name"] = v.(string)
	}

	if v, ok := d.GetOk("priority"); ok {
		sdwanQos["priority"] = v.(string)
	}

	if v, ok := d.GetOk("bandwidth_guarantee"); ok {

		bandwidthGuaranteeList := v.([]interface{})

		if len(bandwidthGuaranteeList) > 0 {

			bandwidthGuaranteePayload := make(map[string]interface{})

			if v, ok := d.GetOkExists("bandwidth_guarantee.0.enabled"); ok {
				bandwidthGuaranteePayload["enabled"] = v.(bool)
			}
			if v, ok := d.GetOk("bandwidth_guarantee.0.unit"); ok {
				bandwidthGuaranteePayload["unit"] = v.(string)
			}
			if v, ok := d.GetOk("bandwidth_guarantee.0.value"); ok {
				bandwidthGuaranteePayload["value"] = v.(int)
			}
			sdwanQos["bandwidth-guarantee"] = bandwidthGuaranteePayload
		}
	}
	if v, ok := d.GetOk("bandwidth_limit"); ok {

		bandwidthLimitList := v.([]interface{})

		if len(bandwidthLimitList) > 0 {

			bandwidthLimitPayload := make(map[string]interface{})

			if v, ok := d.GetOkExists("bandwidth_limit.0.enabled"); ok {
				bandwidthLimitPayload["enabled"] = v.(bool)
			}
			if v, ok := d.GetOk("bandwidth_limit.0.unit"); ok {
				bandwidthLimitPayload["unit"] = v.(string)
			}
			if v, ok := d.GetOk("bandwidth_limit.0.value"); ok {
				bandwidthLimitPayload["value"] = v.(int)
			}
			sdwanQos["bandwidth-limit"] = bandwidthLimitPayload
		}
	}
	if v, ok := d.GetOk("dscp_tagging"); ok {

		dscpTaggingList := v.([]interface{})

		if len(dscpTaggingList) > 0 {

			dscpTaggingPayload := make(map[string]interface{})

			if v, ok := d.GetOkExists("dscp_tagging.0.enabled"); ok {
				dscpTaggingPayload["enabled"] = v.(bool)
			}
			if v, ok := d.GetOk("dscp_tagging.0.dscp"); ok {
				dscpTaggingPayload["dscp"] = v.(string)
			}
			sdwanQos["dscp-tagging"] = dscpTaggingPayload
		}
	}
	if v, ok := d.GetOk("color"); ok {
		sdwanQos["color"] = v.(string)
	}

	if v, ok := d.GetOk("comments"); ok {
		sdwanQos["comments"] = v.(string)
	}

	if v, ok := d.GetOk("tags"); ok {
		sdwanQos["tags"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanQos["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanQos["ignore-errors"] = v.(bool)
	}

	log.Println("Create SdwanQos - Map = ", sdwanQos)

	addSdwanQosRes, err := client.ApiCall("add-sdwan-qos", sdwanQos, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !addSdwanQosRes.Success {
		if addSdwanQosRes.ErrorMsg != "" {
			return fmt.Errorf(addSdwanQosRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	d.SetId(addSdwanQosRes.GetData()["uid"].(string))

	return readManagementSdwanQos(d, m)
}

func readManagementSdwanQos(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{
		"uid": d.Id(),
	}

	showSdwanQosRes, err := client.ApiCall("show-sdwan-qos", payload, client.GetSessionID(), true, client.IsProxyUsed())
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

	if v := sdwanQos["ignore-warnings"]; v != nil {
		_ = d.Set("ignore_warnings", v)
	}

	if v := sdwanQos["ignore-errors"]; v != nil {
		_ = d.Set("ignore_errors", v)
	}

	return nil

}

func updateManagementSdwanQos(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)
	sdwanQos := make(map[string]interface{})

	sdwanQos["uid"] = d.Id()

	if ok := d.HasChange("name"); ok {
		if v, ok := d.GetOk("name"); ok {
			sdwanQos["new-name"] = v.(string)
		}
	}

	if ok := d.HasChange("priority"); ok {
		sdwanQos["priority"] = d.Get("priority")
	}

	if d.HasChange("bandwidth_guarantee") {

		if v, ok := d.GetOk("bandwidth_guarantee"); ok {

			bandwidthGuaranteeList := v.([]interface{})

			if len(bandwidthGuaranteeList) > 0 {

				bandwidthGuaranteePayload := make(map[string]interface{})

				if v, ok := d.GetOkExists("bandwidth_guarantee.0.enabled"); ok {
					bandwidthGuaranteePayload["enabled"] = v.(bool)
				}
				if v, ok := d.GetOk("bandwidth_guarantee.0.unit"); ok {
					bandwidthGuaranteePayload["unit"] = v.(string)
				}
				if v, ok := d.GetOk("bandwidth_guarantee.0.value"); ok {
					bandwidthGuaranteePayload["value"] = v.(int)
				}
				sdwanQos["bandwidth-guarantee"] = bandwidthGuaranteePayload
			}
		}
	}

	if d.HasChange("bandwidth_limit") {

		if v, ok := d.GetOk("bandwidth_limit"); ok {

			bandwidthLimitList := v.([]interface{})

			if len(bandwidthLimitList) > 0 {

				bandwidthLimitPayload := make(map[string]interface{})

				if v, ok := d.GetOkExists("bandwidth_limit.0.enabled"); ok {
					bandwidthLimitPayload["enabled"] = v.(bool)
				}
				if v, ok := d.GetOk("bandwidth_limit.0.unit"); ok {
					bandwidthLimitPayload["unit"] = v.(string)
				}
				if v, ok := d.GetOk("bandwidth_limit.0.value"); ok {
					bandwidthLimitPayload["value"] = v.(int)
				}
				sdwanQos["bandwidth-limit"] = bandwidthLimitPayload
			}
		}
	}

	if d.HasChange("dscp_tagging") {

		if v, ok := d.GetOk("dscp_tagging"); ok {

			dscpTaggingList := v.([]interface{})

			if len(dscpTaggingList) > 0 {

				dscpTaggingPayload := make(map[string]interface{})

				if v, ok := d.GetOkExists("dscp_tagging.0.enabled"); ok {
					dscpTaggingPayload["enabled"] = v.(bool)
				}
				if v, ok := d.GetOk("dscp_tagging.0.dscp"); ok {
					dscpTaggingPayload["dscp"] = v.(string)
				}
				sdwanQos["dscp-tagging"] = dscpTaggingPayload
			}
		}
	}

	if ok := d.HasChange("color"); ok {
		sdwanQos["color"] = d.Get("color")
	}

	if ok := d.HasChange("comments"); ok {
		sdwanQos["comments"] = d.Get("comments")
	}

	if d.HasChange("tags") {
		if v, ok := d.GetOk("tags"); ok {
			sdwanQos["tags"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanQos["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanQos["ignore-errors"] = v.(bool)
	}

	log.Println("Update SdwanQos - Map = ", sdwanQos)

	updateSdwanQosRes, err := client.ApiCall("set-sdwan-qos", sdwanQos, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !updateSdwanQosRes.Success {
		if updateSdwanQosRes.ErrorMsg != "" {
			return fmt.Errorf(updateSdwanQosRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	return readManagementSdwanQos(d, m)
}

func deleteManagementSdwanQos(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	sdwanQosPayload := map[string]interface{}{
		"uid": d.Id(),
	}

	log.Println("Delete SdwanQos")

	deleteSdwanQosRes, err := client.ApiCall("delete-sdwan-qos", sdwanQosPayload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !deleteSdwanQosRes.Success {
		if deleteSdwanQosRes.ErrorMsg != "" {
			return fmt.Errorf(deleteSdwanQosRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}
	d.SetId("")

	return nil
}
