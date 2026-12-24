resource "aws_vpc_ipam_policy_target" "test" {
{{- template "region" }}
  ipam_policy_id = aws_vpc_ipam_policy.test.id
}

resource "aws_vpc_ipam_policy" "test" {
{{- template "region" }}
  ipam_id = aws_vpc_ipam.test.id
}

resource "aws_vpc_ipam" "test" {
{{- template "region" }}
  tier = "advanced"

  operating_regions {
    region_name = data.aws_region.current.region
  }

  cascade = true
}

data "aws_region" "current" {
{{- template "region" }}
}
