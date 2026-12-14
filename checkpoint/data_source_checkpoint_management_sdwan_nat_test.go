package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementSdwanNat_basic(t *testing.T) {

	objName := "tfTestManagementDataSdwanNat_" + acctest.RandString(6)
	resourceName := "checkpoint_management_sdwan_nat.sdwan_nat"
	dataSourceName := "data.checkpoint_management_data_sdwan_nat.data_sdwan_nat"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementSdwanNatConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "name", resourceName, "name"),
				),
			},
		},
	})

}

func testAccDataSourceManagementSdwanNatConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_nat" "sdwan_nat" {

    name = "%s"
	type = "type_test"
	method = "method_test"
}

data "checkpoint_management_data_sdwan_nat" "data_sdwan_nat" {
    name = "${checkpoint_management_sdwan_nat.sdwan_nat.name}"
}
`, name)
}
