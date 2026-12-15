package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementSdwanLayer_basic(t *testing.T) {

	objName := "tfTestManagementDataSdwanLayer_" + acctest.RandString(6)
	resourceName := "checkpoint_management_sdwan_layer.sdwan_layer"
	dataSourceName := "data.checkpoint_management_data_sdwan_layer.data_sdwan_layer"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementSdwanLayerConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "name", resourceName, "name"),
				),
			},
		},
	})

}

func testAccDataSourceManagementSdwanLayerConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_layer" "sdwan_layer" {

    name = "%s"
	type = "type_test"
	default = false
}

data "checkpoint_management_data_sdwan_layer" "data_sdwan_layer" {
    name = "${checkpoint_management_sdwan_layer.sdwan_layer.name}"
}
`, name)
}
