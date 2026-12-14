---
layout: "checkpoint"
page_title: "checkpoint_management_dscp_service_class"
sidebar_current: "docs-checkpoint-resource-checkpoint-management-dscp-service-class"
description: |-
This resource allows you to execute Check Point Dscp Service Class.
---

# checkpoint_management_dscp_service_class

This resource allows you to execute Check Point Dscp Service Class.

## Example Usage


```hcl
resource "checkpoint_management_dscp_service_class" "example" {
  name = "High-Priority-Service"
  dscp_traffic_classes = ["EF", "AF41",]
  comments = "High priority service class for real-time traffic"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Object name. 
* `dscp_traffic_classes` - (Optional) List of DSCP Traffic Class identifiers (name or uid) that belong to this DSCP Service Class. These define the specific DSCP values (0-63) grouped under this service classification.dscp_traffic_classes blocks are documented below.
* `color` - (Optional) Color of the object. Should be one of existing colors. 
* `comments` - (Optional) Comments string. 
* `tags` - (Optional) Collection of tag identifiers.tags blocks are documented below.
* `ignore_warnings` - (Optional) Apply changes ignoring warnings. 
* `ignore_errors` - (Optional) Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored. 
