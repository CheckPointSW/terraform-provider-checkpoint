package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementSdwanSection_basic(t *testing.T) {

	objName := "tfTestManagementDataSdwanSection_" + acctest.RandString(6)
	resourceName := "checkpoint_management_sdwan_section.sdwan_section"
	dataSourceName := "data.checkpoint_management_data_sdwan_section.data_sdwan_section"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementSdwanSectionConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "name", resourceName, "name"),
				),
			},
		},
	})

}

func testAccDataSourceManagementSdwanSectionConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_section" "sdwan_section" {

    name = "%s"
	type = "type_test"
	read_only = false
}

data "checkpoint_management_data_sdwan_section" "data_sdwan_section" {
    name = "${checkpoint_management_sdwan_section.sdwan_section.name}"
}
`, name)
}
