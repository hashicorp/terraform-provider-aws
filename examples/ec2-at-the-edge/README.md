<!-- Copyright IBM Corp. 2014, 2026 -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# EC2 at the edge example

Creates:

- 1 VPC with 1 subnet (the instance's primary interface)
- 1 `virtual-edge` secondary network with 1 `/28` secondary subnet
- 1 virtual edge network gateway, with a route table associated to the secondary subnet and a route to the internet
- 1 secondary network ACL (HTTPS, BGP, BFD and TCP return traffic in; everything out) associated with the secondary subnet
- 1 instance double-homed in the VPC subnet and the secondary subnet

```shell
terraform init
terraform apply \
  -var aws_region=<region> \
  -var availability_zone_id=<availability zone ID> \
  -var instance_type=<type supporting secondary interfaces>
```

Notes:

- Requires access to the EC2 at the edge APIs in the chosen region.
- `instance_type` has no default because only some types support secondary interfaces; `secondary_network_card_index` must reference a network card of that type.
