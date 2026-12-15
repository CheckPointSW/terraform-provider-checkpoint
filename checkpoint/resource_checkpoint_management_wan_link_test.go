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

func TestAccCheckpointManagementWanLink_basic(t *testing.T) {

	var wanLinkMap map[string]interface{}
	resourceName := "checkpoint_management_wan_link.test"
	objName := "tfTestManagementWanLink_" + acctest.RandString(6)

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	} else if context == "" {
		t.Skip("Env CHECKPOINT_CONTEXT must be specified to run this acc test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckpointManagementWanLinkDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccManagementWanLinkConfig(objName, "private", "private wan link"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCheckpointManagementWanLinkExists(resourceName, &wanLinkMap),
					testAccCheckCheckpointManagementWanLinkAttributes(&wanLinkMap, objName, "private", "private wan link"),
				),
			},
		},
	})
}

func testAccCheckpointManagementWanLinkDestroy(s *terraform.State) error {

	client := testAccProvider.Meta().(*checkpoint.ApiClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "checkpoint_management_wan_link" {
			continue
		}
		if rs.Primary.ID != "" {
			res, _ := client.ApiCall("show-wan-link", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
			if res.Success {
				return fmt.Errorf("WanLink object (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
	return nil
}

func testAccCheckCheckpointManagementWanLinkExists(resourceTfName string, res *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceTfName]
		if !ok {
			return fmt.Errorf("Resource not found: %s", resourceTfName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("WanLink ID is not set")
		}

		client := testAccProvider.Meta().(*checkpoint.ApiClient)

		response, err := client.ApiCall("show-wan-link", map[string]interface{}{"uid": rs.Primary.ID}, client.GetSessionID(), true, client.IsProxyUsed())
		if !response.Success {
			return err
		}

		*res = response.GetData()

		return nil
	}
}

func testAccCheckCheckpointManagementWanLinkAttributes(wanLinkMap *map[string]interface{}, name string, wanLinkType string, comments string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		wanLinkName := (*wanLinkMap)["name"].(string)
		if !strings.EqualFold(wanLinkName, name) {
			return fmt.Errorf("name is %s, expected %s", name, wanLinkName)
		}
		wanLinkWanLinkType := (*wanLinkMap)["wan-link-type"].(string)
		if !strings.EqualFold(wanLinkWanLinkType, wanLinkType) {
			return fmt.Errorf("wanLinkType is %s, expected %s", wanLinkType, wanLinkWanLinkType)
		}
		wanLinkComments := (*wanLinkMap)["comments"].(string)
		if !strings.EqualFold(wanLinkComments, comments) {
			return fmt.Errorf("comments is %s, expected %s", comments, wanLinkComments)
		}
		return nil
	}
}

func testAccManagementWanLinkConfig(name string, wanLinkType string, comments string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_wan_link" "test" {
        name = "%s"
        wan_link_type = "%s"
        comments = "%s"
}
`, name, wanLinkType, comments)
}
