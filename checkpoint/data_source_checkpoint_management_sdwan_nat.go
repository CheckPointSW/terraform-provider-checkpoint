package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceManagementSdwanNat() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceManagementSdwanNatRead,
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
			"method": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "NAT method type.",
			},
			"mapping": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of NAT Gateway settings that define how NAT decisions are applied per WAN link.Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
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

func dataSourceManagementSdwanNatRead(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{}

	if v, ok := d.GetOk("name"); ok {
		payload["name"] = v.(string)
	} else if v, ok := d.GetOk("uid"); ok {
		payload["uid"] = v.(string)
	} else {
		return fmt.Errorf("Either name or uid must be specified")
	}

	showSdwanNatRes, err := client.ApiCall("show-sdwan-nat", payload, client.GetSessionID(), true, false)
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

	if v := sdwanNat["uid"]; v != nil {
		d.SetId(v.(string))
	}

	if v := sdwanNat["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if v := sdwanNat["method"]; v != nil {
		_ = d.Set("method", v)
	}

	if sdwanNat["mapping"] != nil {
		mappingJson, ok := sdwanNat["mapping"].([]interface{})
		if ok {
			mappingIds := make([]string, 0)
			if len(mappingJson) > 0 {
				for _, mapping := range mappingJson {
					mapping := mapping.(map[string]interface{})
					mappingIds = append(mappingIds, mapping["name"].(string))
				}
			}
			_ = d.Set("mapping", mappingIds)
		}
	} else {
		_ = d.Set("mapping", nil)
	}

	if v := sdwanNat["color"]; v != nil {
		_ = d.Set("color", v)
	}

	if v := sdwanNat["comments"]; v != nil {
		_ = d.Set("comments", v)
	}

	if v := sdwanNat["icon"]; v != nil {
		_ = d.Set("icon", v)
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

	if v := sdwanNat["uid"]; v != nil {
		_ = d.Set("uid", v)
	}

	return nil

}
