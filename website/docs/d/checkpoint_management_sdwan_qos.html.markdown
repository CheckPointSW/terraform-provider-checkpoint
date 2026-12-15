---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_qos"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-sdwan-qos"
description: |-
Use this data source to get information on an existing Check Point Sdwan Qos.
---

# Data Source: checkpoint_management_sdwan_qos

Use this data source to get information on an existing Check Point Sdwan Qos.

## Example Usage

```hcl
data "checkpoint_management_sdwan_qos" "data_test" {
    name = "sdwan-qos1"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) Object name.
* `uid` - (Optional) Object unique identifier.
* `priority` - (Computed) Priority assigned to network traffic.
* `bandwidth_guarantee` - (Computed) Minimum guaranteed bandwidth configuration. bandwidth_guarantee blocks are documented below.
* `bandwidth_limit` - (Computed) Maximum bandwidth allocation configuration. bandwidth_limit blocks are documented below.
* `dscp_tagging` - (Computed) DSCP tagging configuration with DSCP Traffic Class object details. dscp_tagging blocks are documented below.
* `color` - (Computed) Color of the object. Should be one of existing colors.
* `comments` - (Computed) Comments string.
* `icon` - (Computed) Object icon.
* `tags` - (Computed) Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.


`bandwidth_guarantee` supports the following:

* `enabled` - (Computed) Bandwidth configuration is enabled.
* `unit` - (Computed) Bandwidth unit type.
* `value` - (Computed) Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps.


`bandwidth_limit` supports the following:

* `enabled` - (Computed) Bandwidth configuration is enabled.
* `unit` - (Computed) Bandwidth unit type.
* `value` - (Computed) Bandwidth value. Range: 1-100 for percentage, at least 1 for mbps.


`dscp_tagging` supports the following:

* `enabled` - (Computed) DSCP tagging is enabled.
* `dscp` - (Computed) DSCP Traffic Class object name.
