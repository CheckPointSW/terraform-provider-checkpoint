---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_nat"
sidebar_current: "docs-checkpoint-resource-checkpoint-management-sdwan-nat"
description: |-
This resource allows you to execute Check Point Sdwan Nat.
---

# checkpoint_management_sdwan_nat

This resource allows you to execute Check Point Sdwan Nat.

## Example Usage


```hcl
resource "checkpoint_management_sdwan_nat" "example" {
  name = "NAT-Method-Static"
  method = "static"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Object name. 
* `method` - (Optional) NAT method type. 
* `color` - (Optional) Color of the object. Should be one of existing colors. 
* `comments` - (Optional) Comments string. 
* `tags` - (Optional) Collection of tag identifiers.tags blocks are documented below.
* `ignore_warnings` - (Optional) Apply changes ignoring warnings. 
* `ignore_errors` - (Optional) Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored.
* `mapping` - (Computed) Names of the NAT Gateway settings that define how NAT decisions are applied per WAN link. Use the `checkpoint_management_sdwan_nat_gateway_settings` resource to add, update or remove NAT Gateway settings.

