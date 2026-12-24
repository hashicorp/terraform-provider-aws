resource "aws_devopsagent_association" "test" {
  agent_space_id = var.DEVOPSAGENT_CONSTELLATION_AGENT_SPACE_ID
  service_id     = var.DEVOPSAGENT_CONSTELLATION_SERVICE_ID

  configuration {
    agentspace {
      target_agent_space_arn = var.DEVOPSAGENT_CONSTELLATION_TARGET_AGENT_SPACE_ARN
      relationship_type      = "lead"
    }
  }
}
