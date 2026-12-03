package checkpoint

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	checkpoint "github.com/CheckPointSW/cp-mgmt-api-go-sdk/APIFiles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestGaiaImportRead(t *testing.T) {
	tests := []struct {
		name     string
		resource func() *schema.Resource
		id       string
		command  string
		response string
		want     map[string]interface{}
	}{
		{
			name: "user group objects and numeric strings", resource: resourceGaiaUser,
			id: `{"name":"existing-user","member_id":"1"}`, command: "show-user",
			response: `{"name":"existing-user","uid":"5555","shell":"/etc/cli.sh","secondary-system-groups":[{"name":"group-a"},"group-b",{},false]}`,
			want:     map[string]interface{}{"name": "existing-user", "uid": 5555, "member_id": "1", "secondary_system_groups.#": 2, "shell": "/etc/cli.sh"},
		},
		{
			name: "user ignores malformed lists", resource: resourceGaiaUser,
			id: "existing-user", command: "show-user",
			response: `{"secondary-system-groups":{},"roles":false,"allow-access-using":"cli","shell":"/etc/cli.sh"}`,
			want:     map[string]interface{}{"secondary_system_groups.#": 0, "roles.#": 0, "shell": "/etc/cli.sh"},
		},
		{
			name: "default route and numeric string rank", resource: resourceGaiaStaticRoute,
			id: `{"address":"0.0.0.0","mask_length":0}`, command: "show-static-route",
			response: `{"address":"0.0.0.0","mask-length":"0","type":"gateway","rank":"25","next-hop":[{"gateway":"192.0.2.1","priority":"default"}]}`,
			want:     map[string]interface{}{"address": "0.0.0.0", "mask_length": 0, "rank": 25, "next_hop.0.gateway": "192.0.2.1", "next_hop.0.priority": "default"},
		},
		{
			name: "route skips malformed list and nonnumeric rank", resource: resourceGaiaStaticRoute,
			id: `{"address":"192.0.2.0","mask_length":24}`, command: "show-static-route",
			response: `{"next-hop":{},"rank":"default","comment":"still read"}`,
			want:     map[string]interface{}{"next_hop.#": 0, "rank": 0, "comment": "still read"},
		},
		{
			name: "ntp skips malformed server list", resource: resourceGaiaNtp,
			id: "{}", command: "show-ntp", response: `{"servers":{},"enabled":true}`,
			want: map[string]interface{}{"servers.#": 0, "enabled": true},
		},
		{
			name: "role skips malformed lists", resource: resourceGaiaRole,
			id: "existing-role", command: "show-role", response: `{"features":{},"extended-commands":false,"users":"admin"}`,
			want: map[string]interface{}{"name": "existing-role", "features.#": 0, "extended_commands.#": 0, "users.#": 0},
		},
		{
			name: "bgp policy selects requested identifier", resource: resourceGaiaInboundRouteFilterBgpPolicy,
			id: "2", command: "show-inbound-route-filter-bgp-policy",
			response: `{"bgp":[{"policy-id":1,"restrict-all-ipv4":false},{"policy-id":"2","restrict-all-ipv4":true}]}`,
			want:     map[string]interface{}{"policy_id": 2, "restrict_all_ipv4": true},
		},
		{
			name: "arp fills initially absent settings", resource: resourceGaiaArp,
			id: "{}", command: "show-arp",
			response: `{"settings":{"cache-size":"4096","auto-cache-size":false,"restriction-level":0,"validity-timeout":"60"}}`,
			want:     map[string]interface{}{"settings.0.cache_size": 4096, "settings.0.auto_cache_size": false, "settings.0.restriction_level": 0, "settings.0.validity_timeout": 60},
		},
		{
			name: "authentication nested objects", resource: resourceGaiaAuthenticationOrder,
			id: "{}", command: "show-authentication-order",
			response: `{"radius":{"enabled":false,"priority":"2"},"tacacs":{"enabled":true,"priority":3},"local":{"priority":1}}`,
			want:     map[string]interface{}{"radius.0.enabled": false, "radius.0.priority": 2, "tacacs.0.priority": 3, "local.0.priority": 1},
		},
		{
			name: "lldp nested objects", resource: resourceGaiaLldp,
			id: "{}", command: "show-lldp",
			response: `{"timers":{"hold-time-multiplier":4,"transmit-interval":"30"},"tlv":{"system-name":true,"management-address":{"enabled":false,"ip-from":"mgmt-interface"}}}`,
			want:     map[string]interface{}{"timers.0.transmit_interval": 30, "tlv.0.system_name": true, "tlv.0.management_address.0.enabled": false, "tlv.0.management_address.0.ip_from": "mgmt-interface"},
		},
		{
			name: "physical interface nested objects", resource: resourceGaiaPhysicalInterface,
			id: "eth1", command: "show-physical-interface",
			response: `{"name":"eth1","ipv4-mask-length":"24","dhcp":{"enabled":false,"leasetime":60},"dhcp6":{"enabled":true},"sd-wan":{"enabled":true,"bandwidth":{"download-speed":"100"},"nat":{"enabled":false,"ip":"192.0.2.1"}}}`,
			want:     map[string]interface{}{"ipv4_mask_length": 24, "dhcp.0.enabled": false, "dhcp.0.leasetime": "60", "dhcp6.0.enabled": true, "sd_wan.0.bandwidth.0.download_speed": "100", "sd_wan.0.nat.0.ip": "192.0.2.1"},
		},
		{
			name: "scheduled job nested recurrence", resource: resourceGaiaScheduledJob,
			id: "existing-job", command: "show-scheduled-job",
			response: `{"name":"existing-job","command":"/bin/true","recurrence":{"type":"interval","interval":"17","time-of-day":{"hour":2,"minute":"30"},"hourly":{"hours-of-day":["1","2"],"minute":5}}}`,
			want:     map[string]interface{}{"recurrence.0.interval": 17, "recurrence.0.time_of_day.0.minute": 30, "recurrence.0.hourly.0.hours_of_day.#": 2, "recurrence.0.hourly.0.minute": 5},
		},
		{
			name: "snapshot nested settings", resource: resourceGaiaScheduledSnapshot,
			id: "{}", command: "show-scheduled-snapshot",
			response: `{"host":{"target":"local"},"recurrence":{"pattern":"daily","time":{"hour":2,"minute":"30"}},"retention-policy":{"max-snapshots-to-keep":"5","keep-disk-space-above-in-gb":20}}`,
			want:     map[string]interface{}{"host.0.target": "local", "recurrence.0.time.0.minute": 30, "retention_policy.0.max_snapshots_to_keep": 5},
		},
		{
			name: "snmp nested settings", resource: resourceGaiaSnmp,
			id: "{}", command: "show-snmp",
			response: `{"pre-defined-traps-settings":{"polling-frequency":"30"},"custom-traps-settings":{"clear-trap-amount":3,"clear-trap-interval":"5"},"vsx-settings":{"enabled":true,"vs-access":"all"}}`,
			want:     map[string]interface{}{"pre_defined_traps_settings.0.polling_frequency": 30, "custom_traps_settings.0.clear_trap_interval": 5, "vsx_settings.0.enabled": true},
		},
		{
			name: "snmp trap explicit API keys and unavailable threshold", resource: resourceGaiaSnmpPreDefinedTraps,
			id: "{}", command: "show-snmp-pre-defined-traps",
			response: `{"authorizationError":{"enabled":true},"coldStart":{"enabled":false,"reboot-only":true,"threshold":"n/a"}}`,
			want:     map[string]interface{}{"authorizationerror.0.enabled": true, "coldstart.0.enabled": false, "coldstart.0.reboot_only": true, "coldstart.0.threshold": 0},
		},
		{
			name: "syslog tls object", resource: resourceGaiaSyslog,
			id: "{}", command: "show-syslog",
			response: `{"tls-configuration":{"ca-certification":"ca","public-key":"public"}}`,
			want:     map[string]interface{}{"tls_configuration.0.ca_certification": "ca", "tls_configuration.0.public_key": "public"},
		},
		{
			name: "nfs response wrapper", resource: resourceGaiaNfsMountSettings,
			id: "{}", command: "show-nfs-mount-settings", response: `{"NFS-Version-4-Settings":{"timeout":"5"}}`,
			want: map[string]interface{}{"timeout": 5},
		},
		{
			name: "partition response wrapper", resource: resourceGaiaLightshotPartition,
			id: "{}", command: "show-lightshot-partition", response: `{"lightshot-partition":{"size":"0","used":10,"available":"20"}}`,
			want: map[string]interface{}{"size": 0, "used": 10, "available": 20},
		},
		{
			name: "existing date and timezone normalization", resource: resourceGaiaTimeAndDate,
			id: "{}", command: "show-time-and-date", response: `{"date":"24-11-2026","timezone":"Etc / UTC"}`,
			want: map[string]interface{}{"date": "2026-11-24", "timezone": "Etc/UTC"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			var payload map[string]interface{}
			client := gaiaReadTestClient(t, func(w http.ResponseWriter, request *http.Request) {
				calls++
				if request.URL.Path != "/gaia_api/"+tt.command {
					t.Errorf("unexpected API call: %s", request.URL.Path)
				}
				if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.response))
			})
			r := tt.resource()
			d := schema.TestResourceDataRaw(t, r.Schema, nil)
			d.SetId(tt.id)
			if _, err := r.Importer.State(d, nil); err != nil {
				t.Fatal(err)
			}
			id := d.Id()
			if err := r.Read(d, client); err != nil {
				t.Fatal(err)
			}
			if calls != 1 || d.Id() != id {
				t.Fatalf("Read made %d API calls, ID %q; want one show call and ID %q", calls, d.Id(), id)
			}
			if tt.command == "show-user" && strings.HasPrefix(tt.id, "{") && payload["member-id"] != "1" {
				t.Errorf("Read lost member context: %v", payload)
			}
			if tt.command == "show-static-route" && strings.Contains(tt.id, "0.0.0.0") && payload["mask-length"] != float64(0) {
				t.Errorf("Read lost zero mask length: %v", payload)
			}
			for key, want := range tt.want {
				if got := d.Get(key); !reflect.DeepEqual(got, want) {
					t.Errorf("%s = %#v, want %#v", key, got, want)
				}
			}
		})
	}
}

func TestGaiaReadAPIError(t *testing.T) {
	client := gaiaReadTestClient(t, func(w http.ResponseWriter, request *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"generic_error","message":"read failed"}`))
	})
	r := resourceGaiaNtp()
	d := schema.TestResourceDataRaw(t, r.Schema, nil)
	d.SetId("existing-id")
	if err := r.Read(d, client); err == nil {
		t.Fatal("Read must return API errors")
	}
	if d.Id() != "existing-id" {
		t.Fatal("API error cleared the existing ID")
	}
}

func gaiaReadTestClient(t *testing.T, handler http.HandlerFunc) *checkpoint.ApiClient {
	t.Helper()
	// The SDK configures the default transport when certificate checking is disabled.
	original := http.DefaultTransport
	http.DefaultTransport = original.(*http.Transport).Clone()
	t.Cleanup(func() { http.DefaultTransport = original })
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	host, portText, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "https://"))
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	return checkpoint.APIClient(checkpoint.ApiClientArgs{
		Server: host, Port: port, Context: "gaia_api", Sid: "test-session",
		IgnoreServerCertificate: true, Timeout: time.Second, AutoPublishBatchSize: -1,
	})
}
