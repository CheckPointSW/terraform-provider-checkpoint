package checkpoint

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCheckpointManagementSdwanNatGatewaySettings_basic(t *testing.T) {

	resourceName := "checkpoint_management_sdwan_nat_gateway_settings.sdwan_nat_gateway_settings"
	dataSourceName := "data.checkpoint_management_sdwan_nat_gateway_settings.data_sdwan_nat_gateway_settings"

	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceManagementSdwanNatGatewaySettingsConfig("sdwannat", "gw-1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "uid", resourceName, "id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "gateway", resourceName, "gateway"),
					resource.TestCheckResourceAttrPair(dataSourceName, "sdwan_nat", resourceName, "sdwan_nat"),
				),
			},
		},
	})

}

func testAccDataSourceManagementSdwanNatGatewaySettingsConfig(sdwanNat string, gateway string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_nat_gateway_settings" "sdwan_nat_gateway_settings" {
    sdwan_nat = "%s"
    gateway = "%s"
    overlay {
        nat_action = "HIDE_BEHIND_GATEWAY"
    }
}

data "checkpoint_management_sdwan_nat_gateway_settings" "data_sdwan_nat_gateway_settings" {
    sdwan_nat = "${checkpoint_management_sdwan_nat_gateway_settings.sdwan_nat_gateway_settings.sdwan_nat}"
    gateway = "${checkpoint_management_sdwan_nat_gateway_settings.sdwan_nat_gateway_settings.gateway}"
}
`, sdwanNat, gateway)
}
