---
subcategory: "EKS (Elastic Kubernetes)"
layout: "aws"
page_title: "AWS: aws_eks_pod_identity_association"
description: |-
  Terraform resource for managing an AWS EKS (Elastic Kubernetes) Pod Identity Association.
---

# Resource: aws_eks_pod_identity_association

Terraform resource for managing an AWS EKS (Elastic Kubernetes) Pod Identity Association.

Creates an EKS Pod Identity association between a service account in an Amazon EKS cluster and an IAM role with EKS Pod Identity. Use EKS Pod Identity to give temporary IAM credentials to pods and the credentials are rotated automatically.

Amazon EKS Pod Identity associations provide the ability to manage credentials for your applications, similar to the way that EC2 instance profiles provide credentials to Amazon EC2 instances.

If a pod uses a service account that has an association, Amazon EKS sets environment variables in the containers of the pod. The environment variables configure the Amazon Web Services SDKs, including the Command Line Interface, to use the EKS Pod Identity credentials.

Pod Identity is a simpler method than IAM roles for service accounts, as this method doesn’t use OIDC identity providers. Additionally, you can configure a role for Pod Identity once, and reuse it across clusters.

## Example Usage

### With Inline Session Policy

```terraform
resource "aws_eks_pod_identity_association" "example" {
  cluster_name    = aws_eks_cluster.example.name
  namespace       = "example"
  service_account = "example-sa"
  role_arn        = aws_iam_role.example.arn

  disable_session_tags = true
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = ["s3:GetObject"]
      Resource = "arn:aws:s3:::my-bucket/*"
    }]
  })
}
```

### Basic Usage

```terraform
data "aws_iam_policy_document" "assume_role" {
  statement {
    effect = "Allow"

    principals {
      type        = "Service"
      identifiers = ["pods.eks.amazonaws.com"]
    }

    actions = [
      "sts:AssumeRole",
      "sts:TagSession"
    ]
  }
}

resource "aws_iam_role" "example" {
  name               = "eks-pod-identity-example"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_iam_role_policy_attachment" "example_s3" {
  policy_arn = "arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess"
  role       = aws_iam_role.example.name
}

resource "aws_eks_pod_identity_association" "example" {
  cluster_name    = aws_eks_cluster.example.name
  namespace       = "example"
  service_account = "example-sa"
  role_arn        = aws_iam_role.example.arn
}
```

## Argument Reference

The following arguments are required:

* `cluster_name` - (Required) The name of the cluster to create the association in.
* `namespace` - (Required) The name of the Kubernetes namespace inside the cluster to create the association in. The service account and the pods that use the service account must be in this namespace.
* `role_arn` - (Required) ARN of the IAM role to associate with the service account. The EKS Pod Identity agent manages credentials to assume this role for applications in the containers in the pods that use this service account.
* `service_account` - (Required) The name of the Kubernetes service account inside the cluster to associate the IAM credentials with.

The following arguments are optional:

* `disable_session_tags` - (Optional) Disable the tags that are automatically added to role session by Amazon EKS. Must be set to `true` when `policy` is specified.
* `policy` - (Optional) An IAM policy in JSON format (as an escaped string) that applies additional restrictions to this Pod Identity association beyond the IAM policies attached to the IAM role. The effective permissions are the intersection of the role's policies and this policy, allowing you to enforce least privilege across multiple associations that share the same role. Requires `disable_session_tags = true`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `target_role_arn` - (Optional) ARN of the IAM role to be chained to the the IAM role specified as `role_arn`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `association_arn` - ARN of the association.
* `association_id` - The ID of the association.
* `external_id` - The unique identifier for this association for a target IAM role. You put this value in the trust policy of the target role, in a Condition to match the sts.ExternalId.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_eks_pod_identity_association.example
  identity = {
    cluster_name   = "example-cluster"
    association_id = "a-yrpsdroc4ei7k6xps"
  }
}

resource "aws_eks_pod_identity_association" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `cluster_name` (String) Name of the EKS Cluster.
* `association_id` (String) ID of the association.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Pod Identity Associations using `cluster_name` and `association_id` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_eks_pod_identity_association.example
  id = "example-cluster,a-yrpsdroc4ei7k6xps"
}
```

Using `terraform import`, import Pod Identity Associations using `cluster_name` and `association_id` separated by a comma (`,`). For example:

```console
% terraform import aws_eks_pod_identity_association.example example-cluster,a-yrpsdroc4ei7k6xps
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `eks:DescribePodIdentityAssociation`
- `eks:ListTagsForResource`

### Write (`apply`)

- `eks:CreatePodIdentityAssociation`
- `eks:DeletePodIdentityAssociation`
- `eks:DescribePodIdentityAssociation`
- `eks:ListTagsForResource`
- `eks:TagResource`
- `eks:UntagResource`
- `eks:UpdatePodIdentityAssociation`
- `iam:PassRole`
- `iam:PassWorkloadIdentityTemplate`
