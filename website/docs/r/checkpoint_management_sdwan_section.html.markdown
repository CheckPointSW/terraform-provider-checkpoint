---
layout: "checkpoint"
page_title: "checkpoint_management_sdwan_section"
sidebar_current: "docs-checkpoint-resource-checkpoint-management-sdwan-section"
description: |-
This resource allows you to execute Check Point Sdwan Section.
---

# checkpoint_management_sdwan_section

This resource allows you to execute Check Point Sdwan Section.

## Example Usage


```hcl
resource "checkpoint_management_sdwan_section" "example" {
  name = "section1"
  position {
    top = "top"
  }
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Object name.
* `position` - (Required) Position in the rulebase. Position blocks are documented below.
* `tags` - (Optional) Collection of tag identifiers.tags blocks are documented below.
* `ignore_warnings` - (Optional) Apply changes ignoring warnings.
* `ignore_errors` - (Optional) Apply changes ignoring errors. You won't be able to publish such a changes. If ignore-warnings flag was omitted - warnings will also be ignored.


`position` supports the following:

* `top` - (Optional) Add section at the top of the rulebase.
* `above` - (Optional) Add section above specific section/rule identified by uid or name.
* `below` - (Optional) Add section below specific section/rule identified by uid or name.
* `bottom` - (Optional) Add section at the bottom of the rulebase.

