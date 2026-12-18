---
subcategory: "EKS (Elastic Kubernetes)"
layout: "aws"
page_title: "AWS: aws_eks_access_policy_association"
description: |-
  Access Entry Policy Association for an EKS Cluster.
---

# Resource: aws_eks_access_policy_association

Access Entry Policy Association for an EKS Cluster.

~> **NOTE:** `aws_eks_access_policy_association` requires a corresponding [`aws_eks_access_entry`](/docs/resources/eks_access_entry) with the same `principal_arn` to exist first. Because `aws_eks_access_policy_association` does not reference attributes from `aws_eks_access_entry` directly, add an explicit `depends_on = [aws_eks_access_entry.example]` when creating both resources in the same configuration.

## Example Usage

```terraform
resource "aws_eks_access_policy_association" "example" {
  cluster_name  = aws_eks_cluster.example.name
  policy_arn    = "arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy"
  principal_arn = aws_iam_user.example.arn

  access_scope {
    type       = "namespace"
    namespaces = ["example-namespace"]
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `cluster_name` - (Required) Name of the EKS Cluster.
* `policy_arn` - (Required) The ARN of the access policy that you're associating.
* `principal_arn` - (Required) The IAM Principal ARN which requires Authentication access to the EKS cluster.
* `access_scope` - (Required) The configuration block to determine the scope of the access. See [`access_scope` Block](#access_scope-block) below.

### `access_scope` Block

The `access_scope` block supports the following arguments.

* `type` - (Required) Valid values are `namespace` or `cluster`.
* `namespaces` - (Optional) The namespaces to which the access scope applies when type is namespace.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `associated_access_policy` - Contains information about the access policy associatieon. See [`associated_access_policy` Block](#associated_access_policy-block) below.

### `associated_access_policy` Block

The `associated_access_policy` block has the following attributes.

* `associated_at` - Date and time in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8) that the policy was associated.
* `modified_at` - Date and time in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8) that the policy was updated.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `20m`)
* `delete` - (Default `40m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_eks_access_policy_association.example
  identity = {
    cluster_name  = "example-cluster"
    principal_arn = "arn:aws:iam::123456789012:role/example"
    policy_arn    = "arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy"
  }
}

resource "aws_eks_access_policy_association" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `cluster_name` (String) Name of the EKS Cluster.
* `principal_arn` (String) IAM principal ARN.
* `policy_arn` - (String) Access policy ARN.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Access Entry Policy Associations using `cluster_name`, `principal_arn`, and `policy_arn` separated by an octothorp (`#`). For example:

```terraform
import {
  to = aws_eks_access_policy_association.example
  id = "example-cluster#arn:aws:iam::123456789012:role/example#arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy"
}
```

Using `terraform import`, import Access Entry Policy Associations using `cluster_name`, `principal_arn`, and `policy_arn` separated by an octothorp (`#`). For example:

```console
% terraform import aws_eks_access_policy_association.example example-cluster#arn:aws:iam::123456789012:role/example#arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy
```
