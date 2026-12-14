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

func TestAccCheckpointManagementSdwanNat_basic(t *testing.T) {

	var sdwanNatMap map[string]interface{}
	resourceName := "checkpoint_management_sdwan_nat.test"
	objName := "tfTestManagementSdwanNat_" + acctest.RandString(6)

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	} else if context == "" {
		t.Skip("Env CHECKPOINT_CONTEXT must be specified to run this acc test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckpointManagementSdwanNatDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccManagementSdwanNatConfig(objName, "static"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCheckpointManagementSdwanNatExists(resourceName, &sdwanNatMap),
					testAccCheckCheckpointManagementSdwanNatAttributes(&sdwanNatMap, objName, "static"),
				),
			},
		},
	})
}

func testAccCheckpointManagementSdwanNatDestroy(s *terraform.State) error {

	client := testAccProvider.Meta().(*checkpoint.ApiClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "checkpoint_management_sdwan_nat" {
			continue
		}
		if rs.Primary.ID != "" {
			res, _ := client.ApiCall("show-sdwan-nat", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
			if res.Success {
				return fmt.Errorf("SdwanNat object (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
	return nil
}

func testAccCheckCheckpointManagementSdwanNatExists(resourceTfName string, res *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceTfName]
		if !ok {
			return fmt.Errorf("Resource not found: %s", resourceTfName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("SdwanNat ID is not set")
		}

		client := testAccProvider.Meta().(*checkpoint.ApiClient)

		response, err := client.ApiCall("show-sdwan-nat", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
		if !response.Success {
			return err
		}

		*res = response.GetData()

		return nil
	}
}

func testAccCheckCheckpointManagementSdwanNatAttributes(sdwanNatMap *map[string]interface{}, name string, method string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		sdwanNatName := (*sdwanNatMap)["name"].(string)
		if !strings.EqualFold(sdwanNatName, name) {
			return fmt.Errorf("name is %s, expected %s", name, sdwanNatName)
		}
		sdwanNatMethod := (*sdwanNatMap)["method"].(string)
		if !strings.EqualFold(sdwanNatMethod, method) {
			return fmt.Errorf("method is %s, expected %s", method, sdwanNatMethod)
		}
		return nil
	}
}

func testAccManagementSdwanNatConfig(name string, method string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_nat" "test" {
        name = "%s"
        method = "%s"
}
`, name, method)
}
