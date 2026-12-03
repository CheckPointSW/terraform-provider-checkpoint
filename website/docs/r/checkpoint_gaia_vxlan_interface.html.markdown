---
layout: "checkpoint"
page_title: "checkpoint_gaia_vxlan_interface"
sidebar_current: "docs-checkpoint-resource-checkpoint-gaia-vxlan-interface"
description: |-
This resource allows you to execute Check Point Vxlan Interface.
---

# checkpoint_gaia_vxlan_interface

This resource allows you to execute Check Point Vxlan Interface.

## Example Usage


```hcl
resource "checkpoint_gaia_vxlan_interface" "example" {
  name              = "vxlan100"
  vxlan_id          = 100
  member_of         = "eth0"
  remote_ip_address = "10.0.0.1"
  destination_port  = 4789
  mtu               = 1450
  ipv6_autoconfig   = false
  comments          = "example vxlan tunnel"
}
```

This example uses an MTU of `1450` with a parent interface MTU of `1500`.
Choose an MTU accepted by Gaia for the parent interface. When setting `mtu`
during creation, also specify the matching interface `name` (`vxlan<vxlan_id>`).
Setting the optional defaults explicitly avoids a later plan proposing to remove
values returned by Gaia, including the destination port, which forces replacement.

## Argument Reference

The following arguments are supported:

* `vxlan_id` - (Required) The Vxlan Network Identifier (aka VNI) 
* `member_of` - (Required) The physical device used for tunnel endpoint communication 
* `remote_ip_address` - (Required) Vxlan remote address 
* `name` - (Optional, Computed) Existing Vxlan Interface name 
* `ipv4_address` - (Optional)  
* `ipv4_mask_length` - (Optional)  
* `enabled` - (Optional)  
* `ipv6_autoconfig` - (Optional)  
* `comments` - (Optional)  
* `ipv6_address` - (Optional)  
* `ipv6_mask_length` - (Optional)  
* `destination_port` - (Optional) The UDP destination port to communicate to the remote Vxlan tunnel endpoint 
* `virtual_system_id` - (Optional) Virtual System ID. Relevant for VSNext setups 
* `mtu` - (Optional)  
* `member_id` - (Computed) Relevant for commands on Scalable and ElasticXL platforms only. When member-id is provided in the login request, show commands during the session will be executed on the specified member, unless a different member-id is provided in a successive requests Set operations will be performed on all members 
* `link_state` - (Computed) Computed field, returned in the response. 
* `speed` - (Computed) Computed field, returned in the response. 
* `duplex` - (Computed) Computed field, returned in the response. 
* `tx_bytes` - (Computed) Computed field, returned in the response. 
* `tx_packets` - (Computed) Computed field, returned in the response. 
* `rx_bytes` - (Computed) Computed field, returned in the response. 
* `rx_packets` - (Computed) Computed field, returned in the response. 
* `ipv6_local_link_address` - (Computed) Computed field, returned in the response. 
* `status` - (Computed) Computed field, returned in the response. status blocks are documented below.


`status` supports the following:

* `link_state` - (Computed) Computed field, returned in the response. 
* `speed` - (Computed) Computed field, returned in the response. 
* `duplex` - (Computed) Computed field, returned in the response. 
* `tx_bytes` - (Computed) Computed field, returned in the response. 
* `tx_packets` - (Computed) Computed field, returned in the response. 
* `rx_bytes` - (Computed) Computed field, returned in the response. 
* `rx_packets` - (Computed) Computed field, returned in the response. 


## Import

Use the existing interface's `name`, such as `vxlan100`, as the import ID, not
the numeric VXLAN identifier (`100`). When creating an interface, the provider
derives its name as `vxlan<vxlan_id>` if the name is omitted.

```shell
terraform import checkpoint_gaia_vxlan_interface.example 'vxlan100'
```

To specify optional read context or filters (`virtual_system_id`, `member_id`), use a JSON object with Terraform attribute names and include all required lookup fields.

```shell
terraform import checkpoint_gaia_vxlan_interface.example '{"name":"vxlan100","member_id":"1_1"}'
```

IDs beginning with `{` must use the JSON-object form; JSON syntax is reserved for structured import IDs.

`member_id` selects the member used for reads; it does not restrict later writes to that member. Gaia set operations retain the scope documented by the resource.

Create a matching resource block before importing, and review `terraform plan` afterward. The importer first validates and records the lookup fields; Terraform then calls the resource reader to fetch existing configuration. Import does not create the resource or recover write-only values such as passwords.
