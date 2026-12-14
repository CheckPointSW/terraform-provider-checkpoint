---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_nat_gateway_settings"
sidebar_current: "docs-checkpoint-resource-checkpoint-management-sdwan-nat-gateway-settings"
description: |-
This resource allows you to execute Check Point Sdwan Nat Gateway Settings.
---

# checkpoint_management_sdwan_nat_gateway_settings

This resource allows you to execute Check Point Sdwan Nat Gateway Settings.

## Example Usage


```hcl
resource "checkpoint_management_sdwan_nat_gateway_settings" "example" {
  sdwan_nat = "SdwanNat"
  gateway   = "gw-1"

  overlay {
    nat_action   = "ADDRESS_RANGE"
    ipv4_address = "10.20.30.40"
  }

  wan_links {
    identifier = "wan-link-1"
    nat_action = "HIDE_BEHIND_GATEWAY"
  }
}
```

## Argument Reference

The following arguments are supported:

* `gateway` - (Required) UID or name of the gateway object. Changing this forces a new resource.
* `sdwan_nat` - (Required) UID or name of the parent SD-WAN NAT object. Changing this forces a new resource.
* `overlay` - (Required) NAT decision for overlay traffic. overlay blocks are documented below.
* `wan_links` - (Optional) NAT decision per WAN Link. wan_links blocks are documented below.
* `ignore_warnings` - (Optional) Apply changes ignoring warnings.
* `ignore_errors` - (Optional) Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored.


`overlay` supports the following:

* `nat_action` - (Optional) NAT action type.
* `ipv4_address` - (Optional) IPv4 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (192.168.1.10) or a range (192.168.1.10-192.168.1.20).
* `ipv6_address` - (Optional) IPv6 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (2001:DB8::1) or a range (2001:DB8::1-2001:DB8::FFFF).


`wan_links` supports the following:

* `identifier` - (Required) WAN-Link identified by the name or UID.
* `nat_action` - (Optional) NAT action type.
* `ipv4_address` - (Optional) IPv4 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (192.168.1.10) or a range (192.168.1.10-192.168.1.20).
* `ipv6_address` - (Optional) IPv6 address or range for NAT translation. Required when nat-action is ADDRESS_RANGE. Format: a single IP address (2001:DB8::1) or a range (2001:DB8::1-2001:DB8::FFFF).
