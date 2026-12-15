---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_rule"
sidebar_current: "docs-checkpoint-resource-checkpoint-management-sdwan-rule"
description: |-
This resource allows you to execute Check Point Sdwan Rule.
---

# checkpoint_management_sdwan_rule

This resource allows you to execute Check Point Sdwan Rule.

## Example Usage


```hcl
resource "checkpoint_management_sdwan_rule" "example" {
  name = "SD-WAN Rule 1"
  position {top = "top"}
  source = ["host1", "host2",]
  destination = ["Any"]
  service = ["http", "https",]
  steering = "Bypass"
  translated_source = "According To Access Nat Policy"
  qos = "Basic-QOS"
  enabled = true
  install_on = ["SD-WAN_GW"]
  comments = "Example SD-WAN rule with all fields"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Rule name. 
* `destination` - (Optional) Collection of Network or Updatable objects identified by the name or UID.destination blocks are documented below.
* `destination_negate` - (Optional) True if negate is set for destination. 
* `enabled` - (Optional) Enable/Disable the rule. 
* `install_on` - (Optional) Which Gateways identified by the name or UID to install the policy on.install_on blocks are documented below.
* `qos` - (Optional) Quality of Service parameter for the SD-WAN rule identified by name or UID. 
* `service` - (Optional) Collection of Service or Applications objects identified by the name or UID.service blocks are documented below.
* `service_negate` - (Optional) True if negate is set for service. 
* `source` - (Optional) Collection of Network or Updatable objects identified by the name or UID.source blocks are documented below.
* `source_negate` - (Optional) True if negate is set for source. 
* `steering` - (Optional) Traffic steering behavior for the SD-WAN rule identified by name or UID. 
* `translated_source` - (Optional) Translated Source for the SD-WAN rule identified by name or UID. 
* `comments` - (Optional) Comments string. 
* `tags` - (Optional) Collection of tag identifiers.tags blocks are documented below.
* `ignore_warnings` - (Optional) Apply changes ignoring warnings. 
* `ignore_errors` - (Optional) Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored. 
* `position` - (Required) Position in the rulebase. Position blocks are documented below. 

`position` supports the following:

* `top` - (Optional) Add rule at the top of the rulebase.
* `above` - (Optional) Add rule above specific section/rule identified by uid or name.
* `below` - (Optional) Add rule below specific section/rule identified by uid or name.
* `bottom` - (Optional) Add rule at the bottom of the rulebase.
