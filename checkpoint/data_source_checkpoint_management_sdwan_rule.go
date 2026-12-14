package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceManagementSdwanRule() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceManagementSdwanRuleRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Rule name.",
			},
			"uid": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Object unique identifier.",
			},
			"rule_number": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Rule number.",
			},
			"package": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Policy Package identified by name or uid.",
			},
			"show_hits": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Show hitcount data.",
			},
			"hits_settings": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Description: "Hitcount settings, define the range if hits to show.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"from_date": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Format: YYYY-MM-DD, YYYY-mm-ddThh:mm:ss.",
						},
						"target": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Target gateway name or UID.",
						},
						"to_date": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Format: YYYY-MM-DD, YYYY-mm-ddThh:mm:ss.",
						},
					},
				},
			},
			"layer": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Layer that holds the Object.",
			},
			"source": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of Network objects identified by the name.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"source_negate": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "True if negate is set for source.",
			},
			"destination": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of Network objects identified by the name.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"destination_negate": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "True if negate is set for destination.",
			},
			"service": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of Service objects identified by the name.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"service_negate": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "True if negate is set for service.",
			},
			"steering": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Traffic steering behavior for the SD-WAN rule identified by name.",
			},
			"translated_source": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Translated Source for the SD-WAN rule identified by name.",
			},
			"qos": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Quality of Service parameter for the SD-WAN rule identified by name.",
			},
			"install_on": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Which Gateways identified by the name to install the policy on.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"enabled": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Enable/Disable the rule.",
			},
			"comments": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Comments string.",
			},
			"tags": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of tag objects identified by the name.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"hits": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Hits count object.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"first_date": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "N/A",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"iso_8601": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Date and time represented in international ISO 8601 format.",
									},
									"posix": {
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Number of milliseconds that have elapsed since 00:00:00, 1 January 1970.",
									},
								},
							},
						},
						"last_date": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "N/A",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"iso_8601": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Date and time represented in international ISO 8601 format.",
									},
									"posix": {
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Number of milliseconds that have elapsed since 00:00:00, 1 January 1970.",
									},
								},
							},
						},
						"level": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "N/A",
						},
						"percentage": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "N/A",
						},
						"value": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "N/A",
						},
					},
				},
			},
		},
	}
}

func dataSourceManagementSdwanRuleRead(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{}

	if v, ok := d.GetOk("name"); ok {
		payload["name"] = v.(string)
	} else if v, ok := d.GetOk("uid"); ok {
		payload["uid"] = v.(string)
	} else if v, ok := d.GetOk("rule_number"); ok {
		payload["rule-number"] = v.(int)
	} else {
		return fmt.Errorf("Either name, uid or rule-number must be specified")
	}

	if v, ok := d.GetOk("package"); ok {
		payload["package"] = v.(string)
	}

	if v, ok := d.GetOkExists("show_hits"); ok {
		payload["show-hits"] = v.(bool)
	}

	if _, ok := d.GetOk("hits_settings"); ok {
		hitsSettingsPayload := make(map[string]interface{})

		if v, ok := d.GetOk("hits_settings.0.from_date"); ok {
			hitsSettingsPayload["from-date"] = v.(string)
		}
		if v, ok := d.GetOk("hits_settings.0.target"); ok {
			hitsSettingsPayload["target"] = v.(string)
		}
		if v, ok := d.GetOk("hits_settings.0.to_date"); ok {
			hitsSettingsPayload["to-date"] = v.(string)
		}
		payload["hits-settings"] = hitsSettingsPayload
	}

	showSdwanRuleRes, err := client.ApiCall("show-sdwan-rule", payload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showSdwanRuleRes.Success {
		return fmt.Errorf(showSdwanRuleRes.ErrorMsg)
	}

	sdwanRule := showSdwanRuleRes.GetData()

	log.Println("Read SdwanRule - Show JSON = ", sdwanRule)

	if v := sdwanRule["uid"]; v != nil {
		_ = d.Set("uid", v)
		d.SetId(v.(string))
	}

	if v := sdwanRule["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if v := sdwanRule["type"]; v != nil {
		_ = d.Set("type", v)
	}

	if v := sdwanRule["layer"]; v != nil {
		_ = d.Set("layer", v)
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

	if v := sdwanRule["steering"]; v != nil {
		_ = d.Set("steering", v.(map[string]interface{})["name"])
	}

	if v := sdwanRule["translated-source"]; v != nil {
		_ = d.Set("translated_source", v.(map[string]interface{})["name"])
	}

	if v := sdwanRule["qos"]; v != nil {
		_ = d.Set("qos", v.(map[string]interface{})["name"])
	}

	if sdwanRule["install-on"] != nil {
		installOnJson, ok := sdwanRule["install-on"].([]interface{})
		if ok {
			installOnIds := make([]string, 0)
			if len(installOnJson) > 0 {
				for _, installOn := range installOnJson {
					installOn := installOn.(map[string]interface{})
					installOnIds = append(installOnIds, installOn["name"].(string))
				}
			}
			_ = d.Set("install_on", installOnIds)
		}
	} else {
		_ = d.Set("install_on", nil)
	}

	if v := sdwanRule["enabled"]; v != nil {
		_ = d.Set("enabled", v)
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

	if v := sdwanRule["hits"]; v != nil {
		hitsShow := v.(map[string]interface{})
		hitsState := make(map[string]interface{})
		if v := hitsShow["first-date"]; v != nil {
			firstDateShow := v.(map[string]interface{})
			firstDateState := make(map[string]interface{})
			if v := firstDateShow["iso-8601"]; v != nil {
				firstDateState["iso_8601"] = v
			}
			if v := firstDateShow["posix"]; v != nil {
				firstDateState["posix"] = v
			}
			hitsState["first_date"] = []interface{}{firstDateState}
		}
		if v := hitsShow["last-date"]; v != nil {
			lastDateShow := v.(map[string]interface{})
			lastDateState := make(map[string]interface{})
			if v := lastDateShow["iso-8601"]; v != nil {
				lastDateState["iso_8601"] = v
			}
			if v := lastDateShow["posix"]; v != nil {
				lastDateState["posix"] = v
			}
			hitsState["last_date"] = []interface{}{lastDateState}
		}
		if v := hitsShow["level"]; v != nil {
			hitsState["level"] = v
		}
		if v := hitsShow["percentage"]; v != nil {
			hitsState["percentage"] = v
		}
		if v := hitsShow["value"]; v != nil {
			hitsState["value"] = v
		}
		_ = d.Set("hits", []interface{}{hitsState})
	}

	return nil
}
