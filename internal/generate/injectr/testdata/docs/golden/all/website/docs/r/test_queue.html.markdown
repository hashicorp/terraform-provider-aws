---
subcategory: "SQS (Simple Queue)"
layout: "aws"
page_title: "AWS: aws_test_queue"
description: |-
  Manages a test queue.
---

# Resource: aws_test_queue

Manages a test queue.

## Import

Text.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `sqs:GetQueueAttributes`
- `sqs:GetQueueUrl`
- `sqs:ListQueueTags`
- `sqs:ListQueues`

### Write (`apply`)

- `sqs:CreateQueue`
- `sqs:DeleteQueue`
- `sqs:GetQueueAttributes`
- `sqs:GetQueueUrl`
- `sqs:ListQueueTags`
- `sqs:ListQueues`
- `sqs:SetQueueAttributes`
- `sqs:TagQueue`
- `sqs:UntagQueue`
