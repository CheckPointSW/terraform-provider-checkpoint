package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceManagementDscpServiceClass() *schema.Resource {
	return &schema.Resource{
		Create: createManagementDscpServiceClass,
		Read:   readManagementDscpServiceClass,
		Update: updateManagementDscpServiceClass,
		Delete: deleteManagementDscpServiceClass,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Object name.",
			},
			"dscp_traffic_classes": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "List of DSCP Traffic Class identifiers (name or uid) that belong to this DSCP Service Class. These define the specific DSCP values (0-63) grouped under this service classification.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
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

func createManagementDscpServiceClass(d *schema.ResourceData, m interface{}) error {
	client := m.(*checkpoint.ApiClient)

	dscpServiceClass := make(map[string]interface{})

	if v, ok := d.GetOk("name"); ok {
		dscpServiceClass["name"] = v.(string)
	}

	if v, ok := d.GetOk("dscp_traffic_classes"); ok {
		dscpServiceClass["dscp-traffic-classes"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOk("color"); ok {
		dscpServiceClass["color"] = v.(string)
	}

	if v, ok := d.GetOk("comments"); ok {
		dscpServiceClass["comments"] = v.(string)
	}

	if v, ok := d.GetOk("tags"); ok {
		dscpServiceClass["tags"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		dscpServiceClass["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		dscpServiceClass["ignore-errors"] = v.(bool)
	}

	log.Println("Create DscpServiceClass - Map = ", dscpServiceClass)

	addDscpServiceClassRes, err := client.ApiCall("add-dscp-service-class", dscpServiceClass, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !addDscpServiceClassRes.Success {
		if addDscpServiceClassRes.ErrorMsg != "" {
			return fmt.Errorf(addDscpServiceClassRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	d.SetId(addDscpServiceClassRes.GetData()["uid"].(string))

	return readManagementDscpServiceClass(d, m)
}

func readManagementDscpServiceClass(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{
		"uid": d.Id(),
	}

	showDscpServiceClassRes, err := client.ApiCall("show-dscp-service-class", payload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showDscpServiceClassRes.Success {
		if objectNotFound(showDscpServiceClassRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showDscpServiceClassRes.ErrorMsg)
	}

	dscpServiceClass := showDscpServiceClassRes.GetData()

	log.Println("Read DscpServiceClass - Show JSON = ", dscpServiceClass)

	if v := dscpServiceClass["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if dscpServiceClass["dscp-traffic-classes"] != nil {
		dscpTrafficClassesJson, ok := dscpServiceClass["dscp-traffic-classes"].([]interface{})
		if ok {
			dscpTrafficClassesIds := make([]string, 0)
			if len(dscpTrafficClassesJson) > 0 {
				for _, dscp_traffic_classes := range dscpTrafficClassesJson {
					dscp_traffic_classes := dscp_traffic_classes.(map[string]interface{})
					dscpTrafficClassesIds = append(dscpTrafficClassesIds, dscp_traffic_classes["name"].(string))
				}
			}
			_ = d.Set("dscp_traffic_classes", dscpTrafficClassesIds)
		}
	} else {
		_ = d.Set("dscp_traffic_classes", nil)
	}

	if v := dscpServiceClass["color"]; v != nil {
		_ = d.Set("color", v)
	}

	if v := dscpServiceClass["comments"]; v != nil {
		_ = d.Set("comments", v)
	}

	if dscpServiceClass["tags"] != nil {
		tagsJson, ok := dscpServiceClass["tags"].([]interface{})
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

	if v := dscpServiceClass["ignore-warnings"]; v != nil {
		_ = d.Set("ignore_warnings", v)
	}

	if v := dscpServiceClass["ignore-errors"]; v != nil {
		_ = d.Set("ignore_errors", v)
	}

	return nil

}

func updateManagementDscpServiceClass(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)
	dscpServiceClass := make(map[string]interface{})

	dscpServiceClass["uid"] = d.Id()

	if ok := d.HasChange("name"); ok {
		if v, ok := d.GetOk("name"); ok {
			dscpServiceClass["new-name"] = v.(string)
		}
	}

	if d.HasChange("dscp_traffic_classes") {
		if v, ok := d.GetOk("dscp_traffic_classes"); ok {
			dscpServiceClass["dscp-traffic-classes"] = v.(*schema.Set).List()
		}
	}

	if ok := d.HasChange("color"); ok {
		dscpServiceClass["color"] = d.Get("color")
	}

	if ok := d.HasChange("comments"); ok {
		dscpServiceClass["comments"] = d.Get("comments")
	}

	if d.HasChange("tags") {
		if v, ok := d.GetOk("tags"); ok {
			dscpServiceClass["tags"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		dscpServiceClass["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		dscpServiceClass["ignore-errors"] = v.(bool)
	}

	log.Println("Update DscpServiceClass - Map = ", dscpServiceClass)

	updateDscpServiceClassRes, err := client.ApiCall("set-dscp-service-class", dscpServiceClass, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !updateDscpServiceClassRes.Success {
		if updateDscpServiceClassRes.ErrorMsg != "" {
			return fmt.Errorf(updateDscpServiceClassRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	return readManagementDscpServiceClass(d, m)
}

func deleteManagementDscpServiceClass(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	dscpServiceClassPayload := map[string]interface{}{
		"uid": d.Id(),
	}

	log.Println("Delete DscpServiceClass")

	deleteDscpServiceClassRes, err := client.ApiCall("delete-dscp-service-class", dscpServiceClassPayload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !deleteDscpServiceClassRes.Success {
		if deleteDscpServiceClassRes.ErrorMsg != "" {
			return fmt.Errorf(deleteDscpServiceClassRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}
	d.SetId("")

	return nil
}
