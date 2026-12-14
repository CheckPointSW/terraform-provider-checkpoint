package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceManagementSdwanRule() *schema.Resource {
	return &schema.Resource{
		Create: createManagementSdwanRule,
		Read:   readManagementSdwanRule,
		Update: updateManagementSdwanRule,
		Delete: deleteManagementSdwanRule,
		Schema: map[string]*schema.Schema{
			"position": &schema.Schema{
				Type:        schema.TypeList,
				MaxItems:    1,
				Required:    true,
				Description: "Position in the rulebase.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"top": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Add rule on top of specific section identified by uid or name",
						},
						"above": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Add rule above specific section/rule identified by uid or name",
						},
						"below": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Add rule below specific section/rule identified by uid or name",
						},
						"bottom": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Add rule in the bottom of specific section identified by uid or name",
						},
					},
				},
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Rule name.",
			},
			"destination": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Collection of Network or Updatable objects identified by the name or UID.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"destination_negate": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "True if negate is set for destination.",
			},
			"enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Enable/Disable the rule.",
			},
			"install_on": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Which Gateways identified by the name or UID to install the policy on.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"qos": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Quality of Service parameter for the SD-WAN rule identified by name or UID.",
				Default:     "Default QoS",
			},
			"service": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Collection of Service or Applications objects identified by the name or UID.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"service_negate": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "True if negate is set for service.",
			},
			"source": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Collection of Network or Updatable objects identified by the name or UID.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"source_negate": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "True if negate is set for source.",
			},
			"steering": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Traffic steering behavior for the SD-WAN rule identified by name or UID.",
				Default:     "None",
			},
			"translated_source": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Translated Source for the SD-WAN rule identified by name or UID.",
				Default:     "According To Access NAT Policy",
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

func createManagementSdwanRule(d *schema.ResourceData, m interface{}) error {
	client := m.(*checkpoint.ApiClient)

	sdwanRule := make(map[string]interface{})

	if v, ok := d.GetOk("name"); ok {
		sdwanRule["name"] = v.(string)
	}

	if v, ok := d.GetOk("destination"); ok {
		sdwanRule["destination"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("destination_negate"); ok {
		sdwanRule["destination-negate"] = v.(bool)
	}

	if v, ok := d.GetOkExists("enabled"); ok {
		sdwanRule["enabled"] = v.(bool)
	}

	if v, ok := d.GetOk("install_on"); ok {
		sdwanRule["install-on"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOk("qos"); ok {
		sdwanRule["qos"] = v.(string)
	}

	if v, ok := d.GetOk("service"); ok {
		sdwanRule["service"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("service_negate"); ok {
		sdwanRule["service-negate"] = v.(bool)
	}

	if v, ok := d.GetOk("source"); ok {
		sdwanRule["source"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("source_negate"); ok {
		sdwanRule["source-negate"] = v.(bool)
	}

	if v, ok := d.GetOk("steering"); ok {
		sdwanRule["steering"] = v.(string)
	}

	if v, ok := d.GetOk("translated_source"); ok {
		sdwanRule["translated-source"] = v.(string)
	}

	if v, ok := d.GetOk("comments"); ok {
		sdwanRule["comments"] = v.(string)
	}

	if v, ok := d.GetOk("tags"); ok {
		sdwanRule["tags"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanRule["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanRule["ignore-errors"] = v.(bool)
	}

	if _, ok := d.GetOk("position"); ok {
		if v, ok := d.GetOk("position.0.top"); ok {
			if v.(string) == "top" {
				sdwanRule["position"] = "top"
			} else {
				sdwanRule["position"] = map[string]interface{}{"top": v.(string)}
			}
		}
		if v, ok := d.GetOk("position.0.above"); ok {
			sdwanRule["position"] = map[string]interface{}{"above": v.(string)}
		}
		if v, ok := d.GetOk("position.0.below"); ok {
			sdwanRule["position"] = map[string]interface{}{"below": v.(string)}
		}
		if v, ok := d.GetOk("position.0.bottom"); ok {
			if v.(string) == "bottom" {
				sdwanRule["position"] = "bottom"
			} else {
				sdwanRule["position"] = map[string]interface{}{"bottom": v.(string)}
			}
		}
	}
	log.Println("Create SdwanRule - Map = ", sdwanRule)

	addSdwanRuleRes, err := client.ApiCall("add-sdwan-rule", sdwanRule, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !addSdwanRuleRes.Success {
		if addSdwanRuleRes.ErrorMsg != "" {
			return fmt.Errorf(addSdwanRuleRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	d.SetId(addSdwanRuleRes.GetData()["uid"].(string))

	return readManagementSdwanRule(d, m)
}

func readManagementSdwanRule(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{
		"uid": d.Id(),
	}

	showSdwanRuleRes, err := client.ApiCall("show-sdwan-rule", payload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showSdwanRuleRes.Success {
		if objectNotFound(showSdwanRuleRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showSdwanRuleRes.ErrorMsg)
	}

	sdwanRule := showSdwanRuleRes.GetData()

	log.Println("Read SdwanRule - Show JSON = ", sdwanRule)

	if v := sdwanRule["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if sdwanRule["destination"] != nil {
		destinationJson, ok := sdwanRule["destination"].([]interface{})
		if ok {
			destinationIds := make([]string, 0)
			if len(destinationJson) > 0 {
				for _, destination := range destinationJson {
					destination := destination.(map[string]interface{})
					destinationIds = append(destinationIds, destination["name"].(string))
				}
			}
			_ = d.Set("destination", destinationIds)
		}
	} else {
		_ = d.Set("destination", nil)
	}

	if v := sdwanRule["destination-negate"]; v != nil {
		_ = d.Set("destination_negate", v)
	}

	if v := sdwanRule["enabled"]; v != nil {
		_ = d.Set("enabled", v)
	}

	if sdwanRule["install-on"] != nil {
		installOnJson, ok := sdwanRule["install-on"].([]interface{})
		if ok {
			installOnIds := make([]string, 0)
			if len(installOnJson) > 0 {
				for _, install_on := range installOnJson {
					install_on := install_on.(map[string]interface{})
					installOnIds = append(installOnIds, install_on["name"].(string))
				}
			}
			_ = d.Set("install_on", installOnIds)
		}
	} else {
		_ = d.Set("install_on", nil)
	}

	if v := sdwanRule["qos"]; v != nil {
		_ = d.Set("qos", v.(map[string]interface{})["name"])
	}

	if sdwanRule["service"] != nil {
		serviceJson, ok := sdwanRule["service"].([]interface{})
		if ok {
			serviceIds := make([]string, 0)
			if len(serviceJson) > 0 {
				for _, service := range serviceJson {
					service := service.(map[string]interface{})
					serviceIds = append(serviceIds, service["name"].(string))
				}
			}
			_ = d.Set("service", serviceIds)
		}
	} else {
		_ = d.Set("service", nil)
	}

	if v := sdwanRule["service-negate"]; v != nil {
		_ = d.Set("service_negate", v)
	}

	if sdwanRule["source"] != nil {
		sourceJson, ok := sdwanRule["source"].([]interface{})
		if ok {
			sourceIds := make([]string, 0)
			if len(sourceJson) > 0 {
				for _, source := range sourceJson {
					source := source.(map[string]interface{})
					sourceIds = append(sourceIds, source["name"].(string))
				}
			}
			_ = d.Set("source", sourceIds)
		}
	} else {
		_ = d.Set("source", nil)
	}

	if v := sdwanRule["source-negate"]; v != nil {
		_ = d.Set("source_negate", v)
	}

	if v := sdwanRule["steering"]; v != nil {
		_ = d.Set("steering", v.(map[string]interface{})["name"])
	}

	if v := sdwanRule["translated-source"]; v != nil {
		_ = d.Set("translated_source", v.(map[string]interface{})["name"])
	}

	if v := sdwanRule["comments"]; v != nil {
		_ = d.Set("comments", v)
	}

	if sdwanRule["tags"] != nil {
		tagsJson, ok := sdwanRule["tags"].([]interface{})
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

	if v := sdwanRule["ignore-warnings"]; v != nil {
		_ = d.Set("ignore_warnings", v)
	}

	if v := sdwanRule["ignore-errors"]; v != nil {
		_ = d.Set("ignore_errors", v)
	}

	return nil

}

func updateManagementSdwanRule(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)
	sdwanRule := make(map[string]interface{})

	sdwanRule["uid"] = d.Id()

	if ok := d.HasChange("name"); ok {
		if v, ok := d.GetOk("name"); ok {
			sdwanRule["new-name"] = v.(string)
		}
	}

	if d.HasChange("destination") {
		if v, ok := d.GetOk("destination"); ok {
			sdwanRule["destination"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("destination_negate"); ok {
		sdwanRule["destination-negate"] = v.(bool)
	}

	if v, ok := d.GetOkExists("enabled"); ok {
		sdwanRule["enabled"] = v.(bool)
	}

	if d.HasChange("install_on") {
		if v, ok := d.GetOk("install_on"); ok {
			sdwanRule["install_on"] = v.(*schema.Set).List()
		}
	}

	if ok := d.HasChange("qos"); ok {
		sdwanRule["qos"] = d.Get("qos")
	}

	if d.HasChange("service") {
		if v, ok := d.GetOk("service"); ok {
			sdwanRule["service"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("service_negate"); ok {
		sdwanRule["service-negate"] = v.(bool)
	}

	if d.HasChange("source") {
		if v, ok := d.GetOk("source"); ok {
			sdwanRule["source"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("source_negate"); ok {
		sdwanRule["source-negate"] = v.(bool)
	}

	if ok := d.HasChange("steering"); ok {
		sdwanRule["steering"] = d.Get("steering")
	}

	if ok := d.HasChange("translated_source"); ok {
		sdwanRule["translated-source"] = d.Get("translated_source")
	}

	if ok := d.HasChange("comments"); ok {
		sdwanRule["comments"] = d.Get("comments")
	}

	if d.HasChange("tags") {
		if v, ok := d.GetOk("tags"); ok {
			sdwanRule["tags"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanRule["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanRule["ignore-errors"] = v.(bool)
	}

	if ok := d.HasChange("position"); ok {
		if _, ok := d.GetOk("position"); ok {
			if v, ok := d.GetOk("position.0.top"); ok {
				if v.(string) == "top" {
					sdwanRule["new-position"] = "top"
				} else {
					sdwanRule["new-position"] = map[string]interface{}{"top": v.(string)}
				}
			}
			if v, ok := d.GetOk("position.0.above"); ok {
				sdwanRule["new-position"] = map[string]interface{}{"above": v.(string)}
			}
			if v, ok := d.GetOk("position.0.below"); ok {
				sdwanRule["new-position"] = map[string]interface{}{"below": v.(string)}
			}
			if v, ok := d.GetOk("position.0.bottom"); ok {
				if v.(string) == "bottom" {
					sdwanRule["new-position"] = "bottom"
				} else {
					sdwanRule["new-position"] = map[string]interface{}{"bottom": v.(string)}
				}
			}
		}
	}

	log.Println("Update SdwanRule - Map = ", sdwanRule)

	updateSdwanRuleRes, err := client.ApiCall("set-sdwan-rule", sdwanRule, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !updateSdwanRuleRes.Success {
		if updateSdwanRuleRes.ErrorMsg != "" {
			return fmt.Errorf(updateSdwanRuleRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	return readManagementSdwanRule(d, m)
}

func deleteManagementSdwanRule(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	sdwanRulePayload := map[string]interface{}{
		"uid": d.Id(),
	}

	log.Println("Delete SdwanRule")

	deleteSdwanRuleRes, err := client.ApiCall("delete-sdwan-rule", sdwanRulePayload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !deleteSdwanRuleRes.Success {
		if deleteSdwanRuleRes.ErrorMsg != "" {
			return fmt.Errorf(deleteSdwanRuleRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}
	d.SetId("")

	return nil
}
