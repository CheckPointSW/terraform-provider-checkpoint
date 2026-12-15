package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementSdwanRule_basic(t *testing.T) {

	objName := "tfTestManagementDataSdwanRule_" + acctest.RandString(6)
	resourceName := "checkpoint_management_sdwan_rule.sdwan_rule"
	dataSourceName := "data.checkpoint_management_sdwan_rule.data_sdwan_rule"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	} else if context == "" {
		t.Skip("Env CHECKPOINT_CONTEXT must be specified to run this acc test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementSdwanRuleConfig(objName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "uid", resourceName, "id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "steering", resourceName, "steering"),
				),
			},
		},
	})

}

func testAccDataSourceManagementSdwanRuleConfig(name string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_rule" "sdwan_rule" {
    name = "%s"
    position {
        top = "top"
    }
    destination = ["Any"]
}

data "checkpoint_management_sdwan_rule" "data_sdwan_rule" {
    name = "${checkpoint_management_sdwan_rule.sdwan_rule.name}"
}
`, name)
}
