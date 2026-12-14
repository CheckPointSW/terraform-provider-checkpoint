package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceManagementSdwanLayer() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceManagementSdwanLayerRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Object name. Must be unique in the domain.",
			},
			"default": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Define the Layer as Default.",
			},
			"shared": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Define the Layer as Shared.",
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
			"uid": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Object unique identifier.",
			},
		},
	}
}

func dataSourceManagementSdwanLayerRead(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{}

	showSdwanLayerRes, err := client.ApiCall("show-sdwan-layer", payload, client.GetSessionID(), true, false)
	if err != nil {
		return fmt.Errorf(err.Error())
	}
	if !showSdwanLayerRes.Success {
		if objectNotFound(showSdwanLayerRes.GetData()["code"].(string)) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf(showSdwanLayerRes.ErrorMsg)
	}

	sdwanLayer := showSdwanLayerRes.GetData()

	log.Println("Read SdwanLayer - Show JSON = ", sdwanLayer)

	if v := sdwanLayer["uid"]; v != nil {
		d.SetId(v.(string))
	}

	if v := sdwanLayer["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if v := sdwanLayer["default"]; v != nil {
		_ = d.Set("default", v)
	}

	if v := sdwanLayer["shared"]; v != nil {
		_ = d.Set("shared", v)
	}

	if v := sdwanLayer["color"]; v != nil {
		_ = d.Set("color", v)
	}

	if v := sdwanLayer["comments"]; v != nil {
		_ = d.Set("comments", v)
	}

	if v := sdwanLayer["icon"]; v != nil {
		_ = d.Set("icon", v)
	}

	if sdwanLayer["tags"] != nil {
		tagsJson, ok := sdwanLayer["tags"].([]interface{})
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

	if v := sdwanLayer["uid"]; v != nil {
		_ = d.Set("uid", v)
	}

	return nil

}
