package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceManagementSdwanSection() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceManagementSdwanSectionRead,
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
			"tags": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"icon": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Object icon.",
			},
		},
	}
}

func dataSourceManagementSdwanSectionRead(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{}

	if v, ok := d.GetOk("name"); ok {
		payload["name"] = v.(string)
	} else if v, ok := d.GetOk("uid"); ok {
		payload["uid"] = v.(string)
	} else {
		return fmt.Errorf("Either name or uid must be specified")
	}

	showSdwanSectionRes, err := client.ApiCall("show-sdwan-section", payload, client.GetSessionID(), true, false)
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

	if v := sdwanSection["uid"]; v != nil {
		d.SetId(v.(string))
	}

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

	if v := sdwanSection["uid"]; v != nil {
		_ = d.Set("uid", v)
	}

	if v := sdwanSection["icon"]; v != nil {
		_ = d.Set("icon", v)
	}

	return nil

}
