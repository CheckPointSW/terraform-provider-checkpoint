package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementWanLink_basic(t *testing.T) {

	objName := "tfTestManagementDataWanLink_" + acctest.RandString(6)
	resourceName := "checkpoint_management_wan_link.wan_link"
	dataSourceName := "data.checkpoint_management_data_wan_link.data_wan_link"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementWanLinkConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "name", resourceName, "name"),
				),
			},
		},
	})

}

func testAccDataSourceManagementWanLinkConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_wan_link" "wan_link" {

    name = "%s"
	type = "type_test"
	wan_link_type = "wan_link_type_test"
}

data "checkpoint_management_data_wan_link" "data_wan_link" {
    name = "${checkpoint_management_wan_link.wan_link.name}"
}
`, name)
}
