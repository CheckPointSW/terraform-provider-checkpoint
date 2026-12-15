package checkpoint

import (
	"fmt"
	"os"
	"strings"
	"testing"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccCheckpointManagementSdwanRule_basic(t *testing.T) {

	var sdwanRuleMap map[string]interface{}
	resourceName := "checkpoint_management_sdwan_rule.test"
	objName := "tfTestManagementSdwanRule_" + acctest.RandString(6)

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	} else if context == "" {
		t.Skip("Env CHECKPOINT_CONTEXT must be specified to run this acc test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckpointManagementSdwanRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccManagementSdwanRuleConfig(objName, "host1", "host2", "any", "http", "https", "bypass", "according to access nat policy", "basic-qos", true, "example sd-wan rule with all fields"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCheckpointManagementSdwanRuleExists(resourceName, &sdwanRuleMap),
					testAccCheckCheckpointManagementSdwanRuleAttributes(&sdwanRuleMap, objName, "host1", "host2", "any", "http", "https", "bypass", "according to access nat policy", "basic-qos", true, "example sd-wan rule with all fields"),
				),
			},
		},
	})
}

func testAccCheckpointManagementSdwanRuleDestroy(s *terraform.State) error {

	client := testAccProvider.Meta().(*checkpoint.ApiClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "checkpoint_management_sdwan_rule" {
			continue
		}
		if rs.Primary.ID != "" {
			res, _ := client.ApiCall("show-sdwan-rule", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
			if res.Success {
				return fmt.Errorf("SdwanRule object (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
	return nil
}

func testAccCheckCheckpointManagementSdwanRuleExists(resourceTfName string, res *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceTfName]
		if !ok {
			return fmt.Errorf("Resource not found: %s", resourceTfName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("SdwanRule ID is not set")
		}

		client := testAccProvider.Meta().(*checkpoint.ApiClient)

		response, err := client.ApiCall("show-sdwan-rule", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
		if !response.Success {
			return err
		}

		*res = response.GetData()

		return nil
	}
}

func testAccCheckCheckpointManagementSdwanRuleAttributes(sdwanRuleMap *map[string]interface{}, name string, source1 string, source2 string, destination string, service1 string, service2 string, steering string, translatedSource string, qos string, enabled bool, comments string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		sdwanRuleName := (*sdwanRuleMap)["name"].(string)
		if !strings.EqualFold(sdwanRuleName, name) {
			return fmt.Errorf("name is %s, expected %s", name, sdwanRuleName)
		}
		sourceJson := (*sdwanRuleMap)["source"].([]interface{})
		var sourceIds = make([]string, 0)
		if len(sourceJson) > 0 {
			for _, source := range sourceJson {
				sourceTry1, ok := source.(map[string]interface{})
				if ok {
					sourceIds = append([]string{sourceTry1["name"].(string)}, sourceIds...)
				} else {
					sourceTry2 := source.(string)
					sourceIds = append([]string{sourceTry2}, sourceIds...)
				}
			}
		}

		SdwanRulesource1 := sourceIds[0]
		if SdwanRulesource1 != source1 {
			return fmt.Errorf("source1 is %s, expected %s", source1, SdwanRulesource1)
		}
		SdwanRulesource2 := sourceIds[1]
		if SdwanRulesource2 != source2 {
			return fmt.Errorf("source2 is %s, expected %s", source2, SdwanRulesource2)
		}
		serviceJson := (*sdwanRuleMap)["service"].([]interface{})
		var serviceIds = make([]string, 0)
		if len(serviceJson) > 0 {
			for _, service := range serviceJson {
				serviceTry1, ok := service.(map[string]interface{})
				if ok {
					serviceIds = append([]string{serviceTry1["name"].(string)}, serviceIds...)
				} else {
					serviceTry2 := service.(string)
					serviceIds = append([]string{serviceTry2}, serviceIds...)
				}
			}
		}

		SdwanRuleservice1 := serviceIds[0]
		if SdwanRuleservice1 != service1 {
			return fmt.Errorf("service1 is %s, expected %s", service1, SdwanRuleservice1)
		}
		SdwanRuleservice2 := serviceIds[1]
		if SdwanRuleservice2 != service2 {
			return fmt.Errorf("service2 is %s, expected %s", service2, SdwanRuleservice2)
		}
		sdwanRuleSteering := (*sdwanRuleMap)["steering"].(map[string]interface{})["name"].(string)
		if !strings.EqualFold(sdwanRuleSteering, steering) {
			return fmt.Errorf("steering is %s, expected %s", steering, sdwanRuleSteering)
		}
		sdwanRuleTranslatedSource := (*sdwanRuleMap)["translated-source"].(map[string]interface{})["name"].(string)
		if !strings.EqualFold(sdwanRuleTranslatedSource, translatedSource) {
			return fmt.Errorf("translatedSource is %s, expected %s", translatedSource, sdwanRuleTranslatedSource)
		}
		sdwanRuleQos := (*sdwanRuleMap)["qos"].(map[string]interface{})["name"].(string)
		if !strings.EqualFold(sdwanRuleQos, qos) {
			return fmt.Errorf("qos is %s, expected %s", qos, sdwanRuleQos)
		}
		sdwanRuleEnabled := (*sdwanRuleMap)["enabled"].(bool)
		if sdwanRuleEnabled != enabled {
			return fmt.Errorf("enabled is %t, expected %t", enabled, sdwanRuleEnabled)
		}
		sdwanRuleComments := (*sdwanRuleMap)["comments"].(string)
		if !strings.EqualFold(sdwanRuleComments, comments) {
			return fmt.Errorf("comments is %s, expected %s", comments, sdwanRuleComments)
		}
		return nil
	}
}

func testAccManagementSdwanRuleConfig(name string, source1 string, source2 string, destination string, service1 string, service2 string, steering string, translatedSource string, qos string, enabled bool, comments string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_rule" "test" {
        name = "%s"
        position {
          top = "top"
        }
        source = ["%s","%s"]
        destination = ["%s"]
        service = ["%s","%s"]
        steering = "%s"
        translated_source = "%s"
        qos = "%s"
        enabled = %t
        comments = "%s"
}
`, name, source1, source2, destination, service1, service2, steering, translatedSource, qos, enabled, comments)
}
