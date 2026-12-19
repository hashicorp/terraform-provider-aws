resource "aws_ec2_virtual_edge_network_route_server_peer" "test" {
{{- template "region" }}
  secondary_subnet_id     = aws_ec2_secondary_subnet.test.id
  amazon_side_asn         = 64512
  ipv4_peer_address_range = "10.0.0.7/32"
  route_server_endpoint   = "endpoint-1"

  bgp_options {
    peer_asn = 64513
  }
}

resource "aws_ec2_secondary_subnet" "test" {
{{- template "region" }}
  secondary_network_id = aws_ec2_secondary_network.test.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
}

resource "aws_ec2_secondary_network" "test" {
{{- template "region" }}
  network_type         = "virtual-edge"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  vlan_mode            = "access"
  default_native_vlan  = 1
}

{{ template "acctest.ConfigAvailableAZsNoOptInDefaultExclude" }}
