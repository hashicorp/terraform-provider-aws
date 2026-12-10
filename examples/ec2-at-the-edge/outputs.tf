# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

output "instance_id" {
  value = aws_instance.double_homed.id
}

output "vpc_private_ip" {
  value = aws_instance.double_homed.private_ip
}

output "secondary_interface" {
  description = "Secondary interface details (ID, MAC and addresses)."
  value       = aws_instance.double_homed.secondary_network_interface
}

output "gateway_id" {
  value = aws_ec2_virtual_edge_network_gateway.main.id
}
