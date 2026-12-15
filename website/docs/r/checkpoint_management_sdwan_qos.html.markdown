---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_qos"
sidebar_current: "docs-checkpoint-resource-checkpoint-management-sdwan-qos"
description: |-
This resource allows you to execute Check Point Sdwan Qos.
---

# checkpoint_management_sdwan_qos

This resource allows you to execute Check Point Sdwan Qos.

## Example Usage


```hcl
resource "checkpoint_management_sdwan_qos" "example" {
  name = "High-Priority-QoS"
  priority = "high"
  comments = "QoS policy for business-critical traffic"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Object name. 
* `priority` - (Optional) Priority assigned to network traffic. 
* `bandwidth_guarantee` - (Optional) Minimum guaranteed bandwidth.bandwidth_guarantee blocks are documented below.
* `bandwidth_limit` - (Optional) Maximum bandwidth allocation.bandwidth_limit blocks are documented below.
* `dscp_tagging` - (Optional) DSCP tagging configuration.dscp_tagging blocks are documented below.
* `color` - (Optional) Color of the object. Should be one of existing colors. 
* `comments` - (Optional) Comments string. 
* `tags` - (Optional) Collection of tag identifiers.tags blocks are documented below.
* `ignore_warnings` - (Optional) Apply changes ignoring warnings. 
* `ignore_errors` - (Optional) Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored. 


`bandwidth_guarantee` supports the following:

* `enabled` - (Optional) Enable bandwidth configuration. 
* `unit` - (Optional) Bandwidth unit type. 
* `value` - (Optional) Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps. Required when enabled is true. 


`bandwidth_limit` supports the following:

* `enabled` - (Optional) Enable bandwidth configuration. 
* `unit` - (Optional) Bandwidth unit type. 
* `value` - (Optional) Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps. Required when enabled is true. 


`dscp_tagging` supports the following:

* `enabled` - (Optional) Enable dscp tagging. 
* `dscp` - (Optional) UID or name of DSCP Traffic Class object. Required when enabled=true. 
