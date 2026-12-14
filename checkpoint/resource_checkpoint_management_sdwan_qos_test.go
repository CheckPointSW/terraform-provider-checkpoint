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

func TestAccCheckpointManagementSdwanQos_basic(t *testing.T) {

	var sdwanQosMap map[string]interface{}
	resourceName := "checkpoint_management_sdwan_qos.test"
	objName := "tfTestManagementSdwanQos_" + acctest.RandString(6)

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	} else if context == "" {
		t.Skip("Env CHECKPOINT_CONTEXT must be specified to run this acc test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckpointManagementSdwanQosDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccManagementSdwanQosConfig(objName, "high", "qos policy for business-critical traffic"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCheckpointManagementSdwanQosExists(resourceName, &sdwanQosMap),
					testAccCheckCheckpointManagementSdwanQosAttributes(&sdwanQosMap, objName, "high", "qos policy for business-critical traffic"),
				),
			},
		},
	})
}

func testAccCheckpointManagementSdwanQosDestroy(s *terraform.State) error {

	client := testAccProvider.Meta().(*checkpoint.ApiClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "checkpoint_management_sdwan_qos" {
			continue
		}
		if rs.Primary.ID != "" {
			res, _ := client.ApiCall("show-sdwan-qos", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
			if res.Success {
				return fmt.Errorf("SdwanQos object (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
	return nil
}

func testAccCheckCheckpointManagementSdwanQosExists(resourceTfName string, res *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceTfName]
		if !ok {
			return fmt.Errorf("Resource not found: %s", resourceTfName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("SdwanQos ID is not set")
		}

		client := testAccProvider.Meta().(*checkpoint.ApiClient)

		response, err := client.ApiCall("show-sdwan-qos", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
		if !response.Success {
			return err
		}

		*res = response.GetData()

		return nil
	}
}

func testAccCheckCheckpointManagementSdwanQosAttributes(sdwanQosMap *map[string]interface{}, name string, priority string, comments string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		sdwanQosName := (*sdwanQosMap)["name"].(string)
		if !strings.EqualFold(sdwanQosName, name) {
			return fmt.Errorf("name is %s, expected %s", name, sdwanQosName)
		}
		sdwanQosPriority := (*sdwanQosMap)["priority"].(string)
		if !strings.EqualFold(sdwanQosPriority, priority) {
			return fmt.Errorf("priority is %s, expected %s", priority, sdwanQosPriority)
		}
		sdwanQosComments := (*sdwanQosMap)["comments"].(string)
		if !strings.EqualFold(sdwanQosComments, comments) {
			return fmt.Errorf("comments is %s, expected %s", comments, sdwanQosComments)
		}
		return nil
	}
}

func testAccManagementSdwanQosConfig(name string, priority string, comments string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_qos" "test" {
        name = "%s"
        priority = "%s"
        comments = "%s"
}
`, name, priority, comments)
}
