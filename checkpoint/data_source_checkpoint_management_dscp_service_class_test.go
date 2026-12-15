package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementDscpServiceClass_basic(t *testing.T) {

	objName := "tfTestManagementDataDscpServiceClass_" + acctest.RandString(6)
	resourceName := "checkpoint_management_dscp_service_class.dscp_service_class"
	dataSourceName := "data.checkpoint_management_data_dscp_service_class.data_dscp_service_class"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementDscpServiceClassConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "name", resourceName, "name"),
				),
			},
		},
	})

}

func testAccDataSourceManagementDscpServiceClassConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_dscp_service_class" "dscp_service_class" {

    name = "%s"
	type = "type_test"
	read_only = false
}

data "checkpoint_management_data_dscp_service_class" "data_dscp_service_class" {
    name = "${checkpoint_management_dscp_service_class.dscp_service_class.name}"
}
`, name)
}
