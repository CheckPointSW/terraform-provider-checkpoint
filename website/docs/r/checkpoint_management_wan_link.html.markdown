---
layout: "checkpoint"
page_title: "checkpoint_management_wan_link"
sidebar_current: "docs-checkpoint-resource-checkpoint-management-wan-link"
description: |-
This resource allows you to execute Check Point Wan Link.
---

# checkpoint_management_wan_link

This resource allows you to execute Check Point Wan Link.

## Example Usage


```hcl
resource "checkpoint_management_wan_link" "example" {
  name = "MPLS-Link"
  wan_link_type = "private"
  comments = "Private WAN link"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Object name. 
* `color` - (Optional) Color of the object. Should be one of existing colors. 
* `comments` - (Optional) Comments string. 
* `tags` - (Optional) Collection of tag identifiers.tags blocks are documented below.
* `ignore_warnings` - (Optional) Apply changes ignoring warnings. 
* `ignore_errors` - (Optional) Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored. 
* `wan_link_type` - (Optional) Defines whether the WAN Link connects to the public internet or to a private network segment. This classification determines routing behavior, policy enforcement, and SLA monitoring within SD-WAN.
Public - Represents internet-facing links (e.g., broadband, LTE, or DIA connections).
Private - Represents internal or enterprise-managed links (e.g., MPLS, SD-WAN private circuits, or VPN tunnels). 
