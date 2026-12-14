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

func TestAccCheckpointManagementDscpServiceClass_basic(t *testing.T) {

	var dscpServiceClassMap map[string]interface{}
	resourceName := "checkpoint_management_dscp_service_class.test"
	objName := "tfTestManagementDscpServiceClass_" + acctest.RandString(6)

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	} else if context == "" {
		t.Skip("Env CHECKPOINT_CONTEXT must be specified to run this acc test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckpointManagementDscpServiceClassDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccManagementDscpServiceClassConfig(objName, "AF41", "EF", "high priority service class for real-time traffic"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCheckpointManagementDscpServiceClassExists(resourceName, &dscpServiceClassMap),
					testAccCheckCheckpointManagementDscpServiceClassAttributes(&dscpServiceClassMap, objName, "AF41", "EF", "high priority service class for real-time traffic"),
				),
			},
		},
	})
}

func testAccCheckpointManagementDscpServiceClassDestroy(s *terraform.State) error {

	client := testAccProvider.Meta().(*checkpoint.ApiClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "checkpoint_management_dscp_service_class" {
			continue
		}
		if rs.Primary.ID != "" {
			res, _ := client.ApiCall("show-dscp-service-class", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
			if res.Success {
				return fmt.Errorf("DscpServiceClass object (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
	return nil
}

func testAccCheckCheckpointManagementDscpServiceClassExists(resourceTfName string, res *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceTfName]
		if !ok {
			return fmt.Errorf("Resource not found: %s", resourceTfName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("DscpServiceClass ID is not set")
		}

		client := testAccProvider.Meta().(*checkpoint.ApiClient)

		response, err := client.ApiCall("show-dscp-service-class", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
		if !response.Success {
			return err
		}

		*res = response.GetData()

		return nil
	}
}

func testAccCheckCheckpointManagementDscpServiceClassAttributes(dscpServiceClassMap *map[string]interface{}, name string, dscpTrafficClasses1 string, dscpTrafficClasses2 string, comments string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		dscpServiceClassName := (*dscpServiceClassMap)["name"].(string)
		if !strings.EqualFold(dscpServiceClassName, name) {
			return fmt.Errorf("name is %s, expected %s", name, dscpServiceClassName)
		}
		dscpTrafficClassesJson := (*dscpServiceClassMap)["dscp-traffic-classes"].([]interface{})
		var dscpTrafficClassesIds = make([]string, 0)
		if len(dscpTrafficClassesJson) > 0 {
			for _, dscpTrafficClasses := range dscpTrafficClassesJson {
				dscpTrafficClassesTry1, ok := dscpTrafficClasses.(map[string]interface{})
				if ok {
					dscpTrafficClassesIds = append([]string{dscpTrafficClassesTry1["name"].(string)}, dscpTrafficClassesIds...)
				} else {
					dscpTrafficClassesTry2 := dscpTrafficClasses.(string)
					dscpTrafficClassesIds = append([]string{dscpTrafficClassesTry2}, dscpTrafficClassesIds...)
				}
			}
		}

		DscpServiceClassdscpTrafficClasses1 := dscpTrafficClassesIds[0]
		if DscpServiceClassdscpTrafficClasses1 != dscpTrafficClasses1 {
			return fmt.Errorf("dscpTrafficClasses1 is %s, expected %s", dscpTrafficClasses1, DscpServiceClassdscpTrafficClasses1)
		}
		DscpServiceClassdscpTrafficClasses2 := dscpTrafficClassesIds[1]
		if DscpServiceClassdscpTrafficClasses2 != dscpTrafficClasses2 {
			return fmt.Errorf("dscpTrafficClasses2 is %s, expected %s", dscpTrafficClasses2, DscpServiceClassdscpTrafficClasses2)
		}
		dscpServiceClassComments := (*dscpServiceClassMap)["comments"].(string)
		if !strings.EqualFold(dscpServiceClassComments, comments) {
			return fmt.Errorf("comments is %s, expected %s", comments, dscpServiceClassComments)
		}
		return nil
	}
}

func testAccManagementDscpServiceClassConfig(name string, dscpTrafficClasses1 string, dscpTrafficClasses2 string, comments string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_dscp_service_class" "test" {
        name = "%s"
        dscp_traffic_classes = ["%s","%s"]
        comments = "%s"
}
`, name, dscpTrafficClasses1, dscpTrafficClasses2, comments)
}
