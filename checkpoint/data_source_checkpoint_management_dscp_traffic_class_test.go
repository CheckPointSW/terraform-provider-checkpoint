package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementDscpTrafficClass_basic(t *testing.T) {

	objName := "tfTestManagementDataDscpTrafficClass_" + acctest.RandString(6)
	resourceName := "checkpoint_management_dscp_traffic_class.dscp_traffic_class"
	dataSourceName := "data.checkpoint_management_data_dscp_traffic_class.data_dscp_traffic_class"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementDscpTrafficClassConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "name", resourceName, "name"),
				),
			},
		},
	})

}

func testAccDataSourceManagementDscpTrafficClassConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_dscp_traffic_class" "dscp_traffic_class" {

    name = "%s"
	type = "type_test"
	read_only = false
}

data "checkpoint_management_data_dscp_traffic_class" "data_dscp_traffic_class" {
    name = "${checkpoint_management_dscp_traffic_class.dscp_traffic_class.name}"
}
`, name)
}
