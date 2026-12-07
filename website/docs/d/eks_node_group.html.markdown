---
subcategory: "EKS (Elastic Kubernetes)"
layout: "aws"
page_title: "AWS: aws_eks_node_group"
description: |-
  Retrieve information about an EKS Node Group
---

# Data Source: aws_eks_node_group

Retrieve information about an EKS Node Group.

## Example Usage

```terraform
data "aws_eks_node_group" "example" {
  cluster_name    = "example"
  node_group_name = "example"
}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `cluster_name` - (Required) Name of the cluster.
* `node_group_name` - (Required) Name of the node group.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `id` - EKS Cluster name and EKS Node Group name separated by a colon (`:`).
* `ami_type` - Type of AMI associated with the EKS Node Group.
* `arn` - ARN of the EKS Node Group.
* `capacity_type` - Type of capacity associated with the EKS Node Group. Valid values: `ON_DEMAND`, `SPOT`.
* `disk_size` - Disk size in GiB for worker nodes.
* `instance_types` - Set of instance types associated with the EKS Node Group.
* `labels` - Key-value map of Kubernetes labels. Only labels that are applied with the EKS API are managed by this argument. Other Kubernetes labels applied to the EKS Node Group will not be managed.
* `launch_template` - Nested attribute containing information about the launch template used to create the EKS Node Group.
    * `id` - The ID of the launch template.
    * `name` - The name of the launch template.
    * `version` - The version number of the launch template.
* `node_role_arn` - ARN of the IAM Role that provides permissions for the EKS Node Group.
* `release_version` - AMI version of the EKS Node Group.
* `remote_access` - Configuration block with remote access settings.
    * `ec2_ssh_key` - EC2 Key Pair name that provides access for SSH communication with the worker nodes in the EKS Node Group.
    * `source_security_group_ids` - Set of EC2 Security Group IDs to allow SSH access (port 22) from on the worker nodes.
* `resources` - List of objects containing information about underlying resources.
    * `autoscaling_groups` - List of objects containing information about Auto Scaling groups.
        * `name` - Name of the Auto Scaling group.
    * `remote_access_security_group_id` - Identifier of the remote access EC2 Security Group.
* `scaling_config` - Configuration block with scaling settings.
    * `desired_size` - Desired number of worker nodes.
    * `max_size` - Maximum number of worker nodes.
    * `min_size` - Minimum number of worker nodes.
* `status` - Status of the EKS Node Group.
* `subnet_ids` - Identifiers of EC2 Subnets to associate with the EKS Node Group.
* `taints` - List of objects containing information about taints applied to the nodes in the EKS Node Group.
    * `key` - The key of the taint.
    * `value` - The value of the taint.
    * `effect` - The effect of the taint.
* `tags` - Key-value map of resource tags.
* `version` - Kubernetes version.
* `warm_pool_config` - Configuration block with EC2 Auto Scaling warm pool settings.
    * `max_group_prepared_capacity` - Maximum number of instances allowed to be in the warm pool combined with the Auto Scaling group.
    * `min_size` - Minimum number of instances maintained in the warm pool.
    * `pool_state` - Instance state that warm pool instances are transitioned to.
    * `reuse_on_scale_in` - Whether instances in the Auto Scaling group are returned to the warm pool on scale in.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `eks:DescribeNodegroup`
