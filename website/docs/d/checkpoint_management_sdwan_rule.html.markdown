---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_rule"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-sdwan-rule"
description: |-
Use this data source to get information on an existing Check Point SD-WAN Rule.
---

# Data Source: checkpoint_management_sdwan_rule

Use this data source to get information on an existing Check Point SD-WAN Rule.

## Example Usage


```hcl
resource "checkpoint_management_sdwan_rule" "sdwan_rule" {
  name = "rule1"
  position {
    top = "top"
  }
  destination = ["Any"]
}

data "checkpoint_management_sdwan_rule" "data_sdwan_rule" {
  name = "${checkpoint_management_sdwan_rule.sdwan_rule.name}"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) Rule name.
* `uid` - (Optional) Object unique identifier.
* `rule_number` - (Optional) Rule number.
* `package` - (Optional) Policy Package identified by name or uid.
* `show_hits` - (Optional) Show hitcount data.
* `hits_settings` - (Optional) Hitcount settings, define the range if hits to show. hits_settings blocks are documented below.
* `type` - (Computed) Object type.
* `layer` - (Computed) Layer that holds the Object.
* `source` - (Computed) Collection of Network objects identified by the name.
* `source_negate` - (Computed) True if negate is set for source.
* `destination` - (Computed) Collection of Network objects identified by the name.
* `destination_negate` - (Computed) True if negate is set for destination.
* `service` - (Computed) Collection of Service objects identified by the name.
* `service_negate` - (Computed) True if negate is set for service.
* `steering` - (Computed) Traffic steering behavior for the SD-WAN rule identified by name.
* `translated_source` - (Computed) Translated Source for the SD-WAN rule identified by name.
* `qos` - (Computed) Quality of Service parameter for the SD-WAN rule identified by name.
* `install_on` - (Computed) Which Gateways identified by the name to install the policy on.
* `enabled` - (Computed) Enable/Disable the rule.
* `comments` - (Computed) Comments string.
* `tags` - (Computed) Collection of tag objects identified by the name.
* `hits` - (Computed) Hits count object. hits blocks are documented below.



`hits_settings` supports the following:

* `from_date` - (Optional) Format: YYYY-MM-DD, YYYY-mm-ddThh:mm:ss.
* `target` - (Optional) Target gateway name or UID.
* `to_date` - (Optional) Format: YYYY-MM-DD, YYYY-mm-ddThh:mm:ss.

`hits` supports the following:

* `first_date` - (Computed) First of hits. first_date blocks are documented below.
* `last_date` - (Computed) Last date of hits. last_date blocks are documented below.
* `level` - (Computed) The level of rule hits.
* `percentage` - (Computed) The percentage of hits.
* `value` - (Computed) The value of hits.


`first_date` supports the following:

* `iso_8601` - (Computed) Date and time represented in international ISO 8601 format.
* `posix` - (Computed) Number of milliseconds that have elapsed since 00:00:00, 1 January 1970.


`last_date` supports the following:

* `iso_8601` - (Computed) Date and time represented in international ISO 8601 format.
* `posix` - (Computed) Number of milliseconds that have elapsed since 00:00:00, 1 January 1970.
