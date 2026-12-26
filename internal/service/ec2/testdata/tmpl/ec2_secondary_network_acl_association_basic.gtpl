resource "aws_ec2_secondary_network_acl_association" "test" {
{{- template "region" }}
  secondary_network_acl_id = aws_ec2_secondary_network_acl.test.id
  secondary_subnet_id      = aws_ec2_secondary_subnet.test.id
}

resource "aws_ec2_secondary_network_acl" "test" {
{{- template "region" }}
  secondary_network_id = aws_ec2_secondary_network.test.id
  address_type         = "ipv4"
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
