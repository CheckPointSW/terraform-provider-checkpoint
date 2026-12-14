package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceManagementWanLink() *schema.Resource {
	return &schema.Resource{
		Create: createManagementWanLink,
		Read:   readManagementWanLink,
		Update: updateManagementWanLink,
		Delete: deleteManagementWanLink,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Object name.",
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
			"wan_link_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Defines whether the WAN Link connects to the public internet or to a private network segment. This classification determines routing behavior, policy enforcement, and SLA monitoring within SD-WAN. Public - Represents internet-facing links (e.g., broadband, LTE, or DIA connections). Private - Represents internal or enterprise-managed links (e.g., MPLS, SD-WAN private circuits, or VPN tunnels).",
				Default:     "public",
			},
		},
	}
}

func createManagementWanLink(d *schema.ResourceData, m interface{}) error {
	client := m.(*checkpoint.ApiClient)

	wanLink := make(map[string]interface{})

	if v, ok := d.GetOk("name"); ok {
		wanLink["name"] = v.(string)
	}

	if v, ok := d.GetOk("color"); ok {
		wanLink["color"] = v.(string)
	}

	if v, ok := d.GetOk("comments"); ok {
		wanLink["comments"] = v.(string)
	}

	if v, ok := d.GetOk("tags"); ok {
		wanLink["tags"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		wanLink["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		wanLink["ignore-errors"] = v.(bool)
	}

	if v, ok := d.GetOk("wan_link_type"); ok {
		wanLink["wan-link-type"] = v.(string)
	}

	log.Println("Create WanLink - Map = ", wanLink)

	addWanLinkRes, err := client.ApiCall("add-wan-link", wanLink, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !addWanLinkRes.Success {
		if addWanLinkRes.ErrorMsg != "" {
			return fmt.Errorf(addWanLinkRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	d.SetId(addWanLinkRes.GetData()["uid"].(string))

	return readManagementWanLink(d, m)
}

func readManagementWanLink(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{
		"uid": d.Id(),
	}

	showWanLinkRes, err := client.ApiCall("show-wan-link", payload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showWanLinkRes.Success {
		if objectNotFound(showWanLinkRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showWanLinkRes.ErrorMsg)
	}

	wanLink := showWanLinkRes.GetData()

	log.Println("Read WanLink - Show JSON = ", wanLink)

	if v := wanLink["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if v := wanLink["color"]; v != nil {
		_ = d.Set("color", v)
	}

	if v := wanLink["comments"]; v != nil {
		_ = d.Set("comments", v)
	}

	if wanLink["tags"] != nil {
		tagsJson, ok := wanLink["tags"].([]interface{})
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

	if v := wanLink["ignore-warnings"]; v != nil {
		_ = d.Set("ignore_warnings", v)
	}

	if v := wanLink["ignore-errors"]; v != nil {
		_ = d.Set("ignore_errors", v)
	}

	if v := wanLink["wan-link-type"]; v != nil {
		_ = d.Set("wan_link_type", v)
	}

	return nil

}

func updateManagementWanLink(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)
	wanLink := make(map[string]interface{})

	wanLink["uid"] = d.Id()

	if ok := d.HasChange("name"); ok {
		if v, ok := d.GetOk("name"); ok {
			wanLink["new-name"] = v.(string)
		}
	}

	if ok := d.HasChange("color"); ok {
		wanLink["color"] = d.Get("color")
	}

	if ok := d.HasChange("comments"); ok {
		wanLink["comments"] = d.Get("comments")
	}

	if d.HasChange("tags") {
		if v, ok := d.GetOk("tags"); ok {
			wanLink["tags"] = v.(*schema.Set).List()
		}
	}

	if v, ok := d.GetOkExists("ignore_warnings"); ok {
		wanLink["ignore-warnings"] = v.(bool)
	}

	if v, ok := d.GetOkExists("ignore_errors"); ok {
		wanLink["ignore-errors"] = v.(bool)
	}

	if ok := d.HasChange("wan_link_type"); ok {
		wanLink["wan-link-type"] = d.Get("wan_link_type")
	}

	log.Println("Update WanLink - Map = ", wanLink)

	updateWanLinkRes, err := client.ApiCall("set-wan-link", wanLink, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !updateWanLinkRes.Success {
		if updateWanLinkRes.ErrorMsg != "" {
			return fmt.Errorf(updateWanLinkRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}

	return readManagementWanLink(d, m)
}

func deleteManagementWanLink(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	wanLinkPayload := map[string]interface{}{
		"uid": d.Id(),
	}

	log.Println("Delete WanLink")

	deleteWanLinkRes, err := client.ApiCall("delete-wan-link", wanLinkPayload, client.GetSessionID(), true, client.IsProxyUsed())
	if err != nil || !deleteWanLinkRes.Success {
		if deleteWanLinkRes.ErrorMsg != "" {
			return fmt.Errorf(deleteWanLinkRes.ErrorMsg)
		}
		return fmt.Errorf(err.Error())
	}
	d.SetId("")

	return nil
}
