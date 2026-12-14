---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_section"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-sdwan-section"
description: |-
Use this data source to get information on an existing Check Point Sdwan Section.
---

# Data Source: checkpoint_management_sdwan_section

Use this data source to get information on an existing Check Point Sdwan Section.

## Example Usage

```hcl
data "checkpoint_management_sdwan_section" "data_test" {
    name = "sdwan-section1"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) Object name.
* `uid` - (Optional) Object unique identifier.
* `icon` - (Computed) Object icon.
* `tags` - (Computed) Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.
