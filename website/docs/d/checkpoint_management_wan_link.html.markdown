---
layout: "checkpoint"
page_title: "checkpoint_management_wan_link"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-wan-link"
description: |-
Use this data source to get information on an existing Check Point Wan Link.
---

# Data Source: checkpoint_management_wan_link

Use this data source to get information on an existing Check Point Wan Link.

## Example Usage

```hcl
data "checkpoint_management_wan_link" "data_test" {
    name = "wan-link1"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) Object name.
* `uid` - (Optional) Object unique identifier.
* `wan_link_type` - (Computed) Defines whether the WAN Link connects to the public internet or to a private network segment. This classification determines routing behavior, policy enforcement, and SLA monitoring within SD-WAN.
* `color` - (Computed) Color of the object. Should be one of existing colors.
* `comments` - (Computed) Comments string.
* `icon` - (Computed) Object icon.
* `tags` - (Computed) Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.
