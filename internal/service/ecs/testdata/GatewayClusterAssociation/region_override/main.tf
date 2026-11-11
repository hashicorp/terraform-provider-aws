# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ecs_gateway_cluster_association" "test" {
  region = var.region

  gateway_arn = var.gateway_arn
  cluster_arn = aws_ecs_cluster.test.arn
}

resource "aws_ecs_cluster" "test" {
  region = var.region

  name = var.rName
}

variable "gateway_arn" {
  description = "ARN of the ECS Gateway"
  type        = string
  nullable    = false
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}
