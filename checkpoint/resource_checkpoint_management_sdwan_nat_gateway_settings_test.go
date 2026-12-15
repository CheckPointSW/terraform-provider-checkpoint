package checkpoint

import (
	"fmt"
	"os"
	"strings"
	"testing"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccCheckpointManagementSdwanNatGatewaySettings_basic(t *testing.T) {

	var sdwanNatGatewaySettingsMap map[string]interface{}
	resourceName := "checkpoint_management_sdwan_nat_gateway_settings.test"
	context := os.Getenv("CHECKPOINT_CONTEXT")
	if context != "web_api" {
		t.Skip("Skipping management test")
	} else if context == "" {
		t.Skip("Env CHECKPOINT_CONTEXT must be specified to run this acc test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckpointManagementSdwanNatGatewaySettingsDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccManagementSdwanNatGatewaySettingsConfig("sdwannat", "gw-1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCheckpointManagementSdwanNatGatewaySettingsExists(resourceName, &sdwanNatGatewaySettingsMap),
					testAccCheckCheckpointManagementSdwanNatGatewaySettingsAttributes(&sdwanNatGatewaySettingsMap, "sdwannat", "gw-1"),
				),
			},
		},
	})
}

func testAccCheckpointManagementSdwanNatGatewaySettingsDestroy(s *terraform.State) error {

	client := testAccProvider.Meta().(*checkpoint.ApiClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "checkpoint_management_sdwan_nat_gateway_settings" {
			continue
		}
		if rs.Primary.ID != "" {
			res, _ := client.ApiCall("show-sdwan-nat-gateway-settings", map[string]interface{}{"gateway": rs.Primary.Attributes["gateway"], "sdwan-nat": rs.Primary.Attributes["sdwan_nat"]}, client.GetSessionID(), true, client.IsProxyUsed())
			if res.Success {
				return fmt.Errorf("SdwanNatGatewaySettings object (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
	return nil
}

func testAccCheckCheckpointManagementSdwanNatGatewaySettingsExists(resourceTfName string, res *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceTfName]
		if !ok {
			return fmt.Errorf("Resource not found: %s", resourceTfName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("SdwanNatGatewaySettings ID is not set")
		}

		client := testAccProvider.Meta().(*checkpoint.ApiClient)

		response, err := client.ApiCall("show-sdwan-nat-gateway-settings", map[string]interface{}{"gateway": rs.Primary.Attributes["gateway"], "sdwan-nat": rs.Primary.Attributes["sdwan_nat"]}, client.GetSessionID(), true, client.IsProxyUsed())
		if !response.Success {
			return err
		}

		*res = response.GetData()

		return nil
	}
}

func testAccCheckCheckpointManagementSdwanNatGatewaySettingsAttributes(sdwanNatGatewaySettingsMap *map[string]interface{}, sdwanNat string, gateway string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		sdwanNatGatewaySettingsSdwanNat := (*sdwanNatGatewaySettingsMap)["sdwan-nat"].(map[string]interface{})["name"].(string)
		if !strings.EqualFold(sdwanNatGatewaySettingsSdwanNat, sdwanNat) {
			return fmt.Errorf("sdwanNat is %s, expected %s", sdwanNat, sdwanNatGatewaySettingsSdwanNat)
		}
		sdwanNatGatewaySettingsGateway := (*sdwanNatGatewaySettingsMap)["gateway"].(map[string]interface{})["name"].(string)
		if !strings.EqualFold(sdwanNatGatewaySettingsGateway, gateway) {
			return fmt.Errorf("gateway is %s, expected %s", gateway, sdwanNatGatewaySettingsGateway)
		}
		return nil
	}
}

func testAccManagementSdwanNatGatewaySettingsConfig(sdwanNat string, gateway string) string {
	return fmt.Sprintf(`
resource "checkpoint_management_sdwan_nat_gateway_settings" "test" {
        sdwan_nat = "%s"
        gateway = "%s"
        overlay {
                nat_action = "HIDE_BEHIND_GATEWAY"
        }
}
`, sdwanNat, gateway)
}
