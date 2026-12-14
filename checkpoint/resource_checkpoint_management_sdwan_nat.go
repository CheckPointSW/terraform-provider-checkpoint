package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceManagementSdwanNat() *schema.Resource {
	return &schema.Resource{
		Create: createManagementSdwanNat,
		Read:   readManagementSdwanNat,
		Update: updateManagementSdwanNat,
		Delete: deleteManagementSdwanNat,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Object name.",
			},
			"method": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "NAT method type.",
				Default:     "hide",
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
			"mapping": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Collection of NAT Gateway settings that define how NAT decisions are applied per WAN link. Use the checkpoint_management_sdwan_nat_gateway_settings resource to add, update or remove NAT Gateway settings.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
	}
}

func createManagementSdwanNat(d *schema.ResourceData, m interface{}) error {
	client := m.(*checkpoint.ApiClient)

	sdwanNat := make(map[string]interface{})

	if v, ok := d.GetOk("name"); ok {
		sdwanNat["name"] = v.(string)
	}

	if v, ok := d.GetOk("method"); ok {
		sdwanNat["method"] = v.(string)
	}

	if v, ok := d.GetOk("color"); ok {
		sdwanNat["color"] = v.(string)
	}

	if v, ok := d.GetOk("comments"); ok {
		sdwanNat["comments"] = v.(string)
	}

	if v, ok := d.GetOk("tags"); ok {
		sdwanNat["tags"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanNat["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanNat["ignore-errors"] = v.(bool)
	}

	log.Println("Create SdwanNat - Map = ", sdwanNat)

	addSdwanNatRes, err := client.ApiCall("add-sdwan-nat", sdwanNat, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !addSdwanNatRes.Success {
		if addSdwanNatRes.ErrorMsg != "" {
			return fmt.Errorf(addSdwanNatRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	d.SetId(addSdwanNatRes.GetData()["uid"].(string))

	return readManagementSdwanNat(d, m)
}

func readManagementSdwanNat(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{
		"uid": d.Id(),
	}

	showSdwanNatRes, err := client.ApiCall("show-sdwan-nat", payload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showSdwanNatRes.Success {
		if objectNotFound(showSdwanNatRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showSdwanNatRes.ErrorMsg)
	}

	sdwanNat := showSdwanNatRes.GetData()

	log.Println("Read SdwanNat - Show JSON = ", sdwanNat)

	if v := sdwanNat["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if v := sdwanNat["method"]; v != nil {
		_ = d.Set("method", v)
	}

	if mappingJson, ok := sdwanNat["mapping"].([]interface{}); ok {
		mappingNames := make([]string, 0)
		for _, mapping := range mappingJson {
			if mappingMap, ok := mapping.(map[string]interface{}); ok {
				if name, ok := mappingMap["name"].(string); ok {
					mappingNames = append(mappingNames, name)
				}
			}
		}
		_ = d.Set("mapping", mappingNames)
	} else {
		_ = d.Set("mapping", nil)
	}

	if v := sdwanNat["color"]; v != nil {
		_ = d.Set("color", v)
	}

	if v := sdwanNat["comments"]; v != nil {
		_ = d.Set("comments", v)
	}

	if sdwanNat["tags"] != nil {
		tagsJson, ok := sdwanNat["tags"].([]interface{})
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

	if v := sdwanNat["ignore-warnings"]; v != nil {
		_ = d.Set("ignore_warnings", v)
	}

	if v := sdwanNat["ignore-errors"]; v != nil {
		_ = d.Set("ignore_errors", v)
	}

	return nil

}

func updateManagementSdwanNat(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)
	sdwanNat := make(map[string]interface{})

	sdwanNat["uid"] = d.Id()

	if ok := d.HasChange("name"); ok {
		if v, ok := d.GetOk("name"); ok {
			sdwanNat["new-name"] = v.(string)
		}
	}

	if ok := d.HasChange("method"); ok {
		sdwanNat["method"] = d.Get("method")
	}

	if ok := d.HasChange("color"); ok {
		sdwanNat["color"] = d.Get("color")
	}

	if ok := d.HasChange("comments"); ok {
		sdwanNat["comments"] = d.Get("comments")
	}

	if d.HasChange("tags") {
		if v, ok := d.GetOk("tags"); ok {
			sdwanNat["tags"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		sdwanNat["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		sdwanNat["ignore-errors"] = v.(bool)
	}

	log.Println("Update SdwanNat - Map = ", sdwanNat)

	updateSdwanNatRes, err := client.ApiCall("set-sdwan-nat", sdwanNat, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !updateSdwanNatRes.Success {
		if updateSdwanNatRes.ErrorMsg != "" {
			return fmt.Errorf(updateSdwanNatRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	return readManagementSdwanNat(d, m)
}

func deleteManagementSdwanNat(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	sdwanNatPayload := map[string]interface{}{
		"uid": d.Id(),
	}

	log.Println("Delete SdwanNat")

	deleteSdwanNatRes, err := client.ApiCall("delete-sdwan-nat", sdwanNatPayload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !deleteSdwanNatRes.Success {
		if deleteSdwanNatRes.ErrorMsg != "" {
			return fmt.Errorf(deleteSdwanNatRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}
	d.SetId("")

	return nil
}
