package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceManagementSdwanSection() *schema.Resource {
	return &schema.Resource{
		Create: createManagementSdwanSection,
		Read:   readManagementSdwanSection,
		Update: updateManagementSdwanSection,
		Delete: deleteManagementSdwanSection,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Object name.",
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
							Description: "N/A",
						},
						"above": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "N/A",
						},
						"below": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "N/A",
						},
						"bottom": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "N/A",
						},
					},
				},
			},
		},
	}
}

func createManagementSdwanSection(d *schema.ResourceData, m interface{}) error {
	client := m.(*checkpoint.ApiClient)

	sdwanSection := make(map[string]interface{})

	if v, ok := d.GetOk("name"); ok {
		sdwanSection["name"] = v.(string)
	}

	if v, ok := d.GetOk("tags"); ok {
		sdwanSection["tags"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanSection["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanSection["ignore-errors"] = v.(bool)
	}

	if _, ok := d.GetOk("position"); ok {
		if v, ok := d.GetOk("position.0.top"); ok {
			if v.(string) == "top" {
				sdwanSection["position"] = "top"
			} else {
				sdwanSection["position"] = map[string]interface{}{"top": v.(string)}
			}
		}
		if v, ok := d.GetOk("position.0.above"); ok {
			sdwanSection["position"] = map[string]interface{}{"above": v.(string)}
		}
		if v, ok := d.GetOk("position.0.below"); ok {
			sdwanSection["position"] = map[string]interface{}{"below": v.(string)}
		}
		if v, ok := d.GetOk("position.0.bottom"); ok {
			if v.(string) == "bottom" {
				sdwanSection["position"] = "bottom"
			} else {
				sdwanSection["position"] = map[string]interface{}{"bottom": v.(string)}
			}
		}
	}
	log.Println("Create SdwanSection - Map = ", sdwanSection)

	addSdwanSectionRes, err := client.ApiCall("add-sdwan-section", sdwanSection, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !addSdwanSectionRes.Success {
		if addSdwanSectionRes.ErrorMsg != "" {
			return fmt.Errorf(addSdwanSectionRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	d.SetId(addSdwanSectionRes.GetData()["uid"].(string))

	return readManagementSdwanSection(d, m)
}

func readManagementSdwanSection(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{
		"uid": d.Id(),
	}

	showSdwanSectionRes, err := client.ApiCall("show-sdwan-section", payload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showSdwanSectionRes.Success {
		if objectNotFound(showSdwanSectionRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showSdwanSectionRes.ErrorMsg)
	}

	sdwanSection := showSdwanSectionRes.GetData()

	log.Println("Read SdwanSection - Show JSON = ", sdwanSection)

	if v := sdwanSection["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if sdwanSection["tags"] != nil {
		tagsJson, ok := sdwanSection["tags"].([]interface{})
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

	if v := sdwanSection["ignore-warnings"]; v != nil {
		_ = d.Set("ignore_warnings", v)
	}

	if v := sdwanSection["ignore-errors"]; v != nil {
		_ = d.Set("ignore_errors", v)
	}

	return nil

}

func updateManagementSdwanSection(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)
	sdwanSection := make(map[string]interface{})

	sdwanSection["uid"] = d.Id()

	if ok := d.HasChange("name"); ok {
		if v, ok := d.GetOk("name"); ok {
			sdwanSection["new-name"] = v.(string)
		}
	}

	if d.HasChange("tags") {
		if v, ok := d.GetOk("tags"); ok {
			sdwanSection["tags"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanSection["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanSection["ignore-errors"] = v.(bool)
	}

	if ok := d.HasChange("position"); ok {
		if _, ok := d.GetOk("position"); ok {
			if v, ok := d.GetOk("position.0.top"); ok {
				if v.(string) == "top" {
					sdwanSection["new-position"] = "top"
				} else {
					sdwanSection["new-position"] = map[string]interface{}{"top": v.(string)}
				}
			}
			if v, ok := d.GetOk("position.0.above"); ok {
				sdwanSection["new-position"] = map[string]interface{}{"above": v.(string)}
			}
			if v, ok := d.GetOk("position.0.below"); ok {
				sdwanSection["new-position"] = map[string]interface{}{"below": v.(string)}
			}
			if v, ok := d.GetOk("position.0.bottom"); ok {
				if v.(string) == "bottom" {
					sdwanSection["new-position"] = "bottom"
				} else {
					sdwanSection["new-position"] = map[string]interface{}{"bottom": v.(string)}
				}
			}
		}
	}

	log.Println("Update SdwanSection - Map = ", sdwanSection)

	updateSdwanSectionRes, err := client.ApiCall("set-sdwan-section", sdwanSection, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !updateSdwanSectionRes.Success {
		if updateSdwanSectionRes.ErrorMsg != "" {
			return fmt.Errorf(updateSdwanSectionRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	return readManagementSdwanSection(d, m)
}

func deleteManagementSdwanSection(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	sdwanSectionPayload := map[string]interface{}{
		"uid": d.Id(),
	}

	log.Println("Delete SdwanSection")

	deleteSdwanSectionRes, err := client.ApiCall("delete-sdwan-section", sdwanSectionPayload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !deleteSdwanSectionRes.Success {
		if deleteSdwanSectionRes.ErrorMsg != "" {
			return fmt.Errorf(deleteSdwanSectionRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}
	d.SetId("")

	return nil
}
