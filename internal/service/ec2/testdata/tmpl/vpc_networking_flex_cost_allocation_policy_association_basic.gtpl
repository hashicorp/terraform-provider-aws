resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
{{- template "region" }}
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.test.id
  network_resource_id         = aws_vpc.test.id
  network_resource_scope_type = "vpc"
}

resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
{{- template "region" }}
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }
}

resource "aws_vpc" "test" {
{{- template "region" }}
  cidr_block = "10.0.0.0/16"
}
