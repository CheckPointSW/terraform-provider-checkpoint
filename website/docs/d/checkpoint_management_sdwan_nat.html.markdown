---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_nat"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-sdwan-nat"
description: |-
Use this data source to get information on an existing Check Point Sdwan Nat.
---

# Data Source: checkpoint_management_sdwan_nat

Use this data source to get information on an existing Check Point Sdwan Nat.

## Example Usage

```hcl
data "checkpoint_management_sdwan_nat" "data_test" {
    name = "sdwan-nat1"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) Object name.
* `uid` - (Optional) Object unique identifier.
* `method` - (Computed) NAT method type.
* `mapping` - (Computed) Collection of NAT Gateway settings that define how NAT decisions are applied per WAN link.Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.
* `color` - (Computed) Color of the object. Should be one of existing colors.
* `comments` - (Computed) Comments string.
* `icon` - (Computed) Object icon.
* `tags` - (Computed) Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.
