---
layout: "checkpoint"
page_title: "checkpoint_management_dscp_service_class"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-dscp-service-class"
description: |-
Use this data source to get information on an existing Check Point Dscp Service Class.
---

# Data Source: checkpoint_management_dscp_service_class

Use this data source to get information on an existing Check Point Dscp Service Class.

## Example Usage

```hcl
data "checkpoint_management_dscp_service_class" "data_test" {
    name = "dscp-service-class1"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) Object name.
* `uid` - (Optional) Object unique identifier.
* `dscp_traffic_classes` - (Computed) Collection of DSCP Traffic Class names that belong to this DSCP Service Class.
* `color` - (Computed) Color of the object. Should be one of existing colors.
* `comments` - (Computed) Comments string.
* `icon` - (Computed) Object icon.
* `tags` - (Computed) Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.
