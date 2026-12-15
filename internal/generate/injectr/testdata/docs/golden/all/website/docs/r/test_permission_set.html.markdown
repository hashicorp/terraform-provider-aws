---
subcategory: "SSO Admin"
layout: "aws"
page_title: "AWS: aws_test_permission_set"
description: |-
  Manages a test permission set.
---

# Resource: aws_test_permission_set

Manages a test permission set.

## Import

Text.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `sso:DescribePermissionSet`
- `sso:GetPermissionSet`
- `sso:ListPermissionSets`

### Write (`apply`)

- `sso:CreatePermissionSet`
- `sso:DeletePermissionSet`
- `sso:DescribePermissionSet`
- `sso:GetPermissionSet`
- `sso:ListPermissionSets`
- `sso:TagResource`
