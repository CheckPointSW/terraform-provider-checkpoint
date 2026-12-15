package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementSdwanQos_basic(t *testing.T) {

	objName := "tfTestManagementDataSdwanQos_" + acctest.RandString(6)
	resourceName := "checkpoint_management_sdwan_qos.sdwan_qos"
	dataSourceName := "data.checkpoint_management_data_sdwan_qos.data_sdwan_qos"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementSdwanQosConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "name", resourceName, "name"),
				),
			},
		},
	})

}

func testAccDataSourceManagementSdwanQosConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_qos" "sdwan_qos" {

    name = "%s"
	priority = "priority_test"
	type = "type_test"
}

data "checkpoint_management_data_sdwan_qos" "data_sdwan_qos" {
    name = "${checkpoint_management_sdwan_qos.sdwan_qos.name}"
}
`, name)
}
