---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_nat_gateway_settings"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-sdwan-nat-gateway-settings"
description: |-
Use this data source to get information on an existing Check Point Sdwan Nat Gateway Settings.
---

# Data Source: checkpoint_management_sdwan_nat_gateway_settings

Use this data source to get information on an existing Check Point Sdwan Nat Gateway Settings.

## Example Usage

```hcl
data "checkpoint_management_sdwan_nat_gateway_settings" "data_test" {
  sdwan_nat = "SdwanNat"
  gateway   = "gw-1"
}
```

## Argument Reference

The following arguments are supported:

* `gateway` - (Required) UID or name of the gateway object.
* `sdwan_nat` - (Required) UID or name of the parent SD-WAN NAT object.
* `uid` - (Computed) Object unique identifier.
* `overlay` - (Computed) NAT decision for overlay traffic. overlay blocks are documented below.
* `wan_links` - (Computed) NAT decision per WAN Link. wan_links blocks are documented below.


`overlay` supports the following:

* `nat_action` - (Computed) NAT action type.
* `ipv4_address` - (Computed) IPv4 address or range for NAT translation.
* `ipv6_address` - (Computed) IPv6 address or range for NAT translation.


`wan_links` supports the following:

* `identifier` - (Computed) WAN Link name.
* `nat_action` - (Computed) NAT action type.
* `ipv4_address` - (Computed) IPv4 address or range for NAT translation.
* `ipv6_address` - (Computed) IPv6 address or range for NAT translation.
