resource "aws_ec2_virtual_edge_network_gateway_route_table_association" "test" {
{{- template "region" }}
  virtual_edge_network_gateway_route_table_id = aws_ec2_virtual_edge_network_gateway_route_table.test.id
  secondary_subnet_id                         = aws_ec2_secondary_subnet.test.id
}

resource "aws_ec2_virtual_edge_network_gateway_route_table" "test" {
{{- template "region" }}
  virtual_edge_network_gateway_id = aws_ec2_virtual_edge_network_gateway.test.id
  address_type                    = "ipv4"
}

resource "aws_ec2_virtual_edge_network_gateway" "test" {
{{- template "region" }}
  secondary_network_id = aws_ec2_secondary_network.test.id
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
