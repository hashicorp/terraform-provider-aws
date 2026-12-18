resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
{{- template "region" }}
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }

{{- template "tags" . }}
}
