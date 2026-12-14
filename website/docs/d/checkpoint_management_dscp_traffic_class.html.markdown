---
layout: "checkpoint"
page_title: "checkpoint_management_dscp_traffic_class"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-dscp-traffic-class"
description: |-
Use this data source to get information on an existing Check Point Dscp Traffic Class.
---

# Data Source: checkpoint_management_dscp_traffic_class

Use this data source to get information on an existing Check Point Dscp Traffic Class.

## Example Usage

```hcl
data "checkpoint_management_dscp_traffic_class" "data_test" {
    name = "dscp-traffic-class1"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) Object name.
* `uid` - (Optional) Object unique identifier.
* `value` - (Computed) DSCP value (0-63). This value identifies the Differentiated Services Code Point used for traffic classification and QoS marking in SD-WAN configurations.
* `color` - (Computed) Color of the object. Should be one of existing colors.
* `comments` - (Computed) Comments string.
* `icon` - (Computed) Object icon.
* `tags` - (Computed) Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.
