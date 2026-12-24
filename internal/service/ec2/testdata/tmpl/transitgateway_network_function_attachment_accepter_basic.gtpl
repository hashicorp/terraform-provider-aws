resource "aws_ec2_transit_gateway_network_function_attachment_accepter" "test" {
{{- template "region" }}
  transit_gateway_attachment_id = aws_ec2_transit_gateway_network_function_attachment.test.id
  vpc_endpoint_service_id       = aws_vpc_endpoint_service.test.id
}

resource "aws_ec2_transit_gateway_network_function_attachment" "test" {
{{- template "region" }}
  availability_zone_ids = aws_subnet.test[*].availability_zone_id
  service_name          = aws_vpc_endpoint_service.test.service_name
  transit_gateway_id    = aws_ec2_transit_gateway.test.id
}

resource "aws_ec2_transit_gateway" "test" {
{{- template "region" }}
  tags = {
    Name = var.rName
  }
}

resource "aws_vpc_endpoint_service" "test" {
{{- template "region" }}
  acceptance_required                           = true
  allowed_transit_gateway_attachment_principals = ["arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"]
  gateway_load_balancer_arns                    = [aws_lb.test.arn]

  tags = {
    Name = var.rName
  }
}

resource "aws_lb" "test" {
{{- template "region" }}
  load_balancer_type = "gateway"
  name               = var.rName
  subnets            = aws_subnet.test[*].id
}

data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

{{ template "acctest.ConfigVPCWithSubnets" 2 }}
