---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_layer"
sidebar_current: "docs-checkpoint-data-source-checkpoint-management-sdwan-layer"
description: |-
Use this data source to get information on an existing Check Point Sdwan Layer.
---

# Data Source: checkpoint_management_sdwan_layer

Use this data source to get information on an existing Check Point Sdwan Layer.

## Example Usage

```hcl
data "checkpoint_management_sdwan_layer" "data_test" {
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Computed) Object name. Must be unique in the domain.
* `uid` - (Computed) Object unique identifier.
* `default` - (Computed) Define the Layer as Default.
* `shared` - (Computed) Define the Layer as Shared.
* `color` - (Computed) Color of the object. Should be one of existing colors.
* `comments` - (Computed) Comments string.
* `icon` - (Computed) Object icon.
* `tags` - (Computed) Collection of tag objects identified by the name or UID. Level of details in the output corresponds to the number of details for search. This table shows the level of details in the Standard level.
