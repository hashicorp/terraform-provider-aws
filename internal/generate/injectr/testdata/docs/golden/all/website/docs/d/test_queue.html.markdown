---
subcategory: "SQS (Simple Queue)"
layout: "aws"
page_title: "AWS: aws_test_queue"
description: |-
  Provides details about a test queue.
---

# Data Source: aws_test_queue

Provides details about a test queue.

## Attribute Reference

Text.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `sqs:GetQueueAttributes`
- `sqs:GetQueueUrl`
- `sqs:ListQueueTags`
