package checkpoint

import (
	"fmt"
	"log"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceManagementDscpServiceClass() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceManagementDscpServiceClassRead,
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
			"dscp_traffic_classes": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Collection of DSCP Traffic Class names that belong to this DSCP Service Class.",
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

func dataSourceManagementDscpServiceClassRead(d *schema.ResourceData, m interface{}) error {

	client := m.(*checkpoint.ApiClient)

	payload := map[string]interface{}{}

	if v, ok := d.GetOk("name"); ok {
		payload["name"] = v.(string)
	} else if v, ok := d.GetOk("uid"); ok {
		payload["uid"] = v.(string)
	} else {
		return fmt.Errorf("Either name or uid must be specified")
	}

	showDscpServiceClassRes, err := client.ApiCall("show-dscp-service-class", payload, client.GetSessionID(), true, false)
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

	if v := dscpServiceClass["uid"]; v != nil {
		d.SetId(v.(string))
	}

	if v := dscpServiceClass["name"]; v != nil {
		_ = d.Set("name", v)
	}

	if dscpServiceClass["dscp-traffic-classes"] != nil {
		dscpTrafficClassesJson, ok := dscpServiceClass["dscp-traffic-classes"].([]interface{})
		if ok {
			dscpTrafficClassesIds := make([]string, 0)
			for _, dscpTrafficClass := range dscpTrafficClassesJson {
				dscpTrafficClassesIds = append(dscpTrafficClassesIds, dscpTrafficClass.(map[string]interface{})["name"].(string))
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

	if v := dscpServiceClass["icon"]; v != nil {
		_ = d.Set("icon", v)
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

	if v := dscpServiceClass["uid"]; v != nil {
		_ = d.Set("uid", v)
	}

	return nil

}
