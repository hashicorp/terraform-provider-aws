---
subcategory: "Managed Streaming for Kafka"
layout: "aws"
page_title: "AWS: aws_msk_cluster"
description: |-
  Terraform resource for managing an AWS Managed Streaming for Kafka cluster.
---

# Resource: aws_msk_cluster

Manages an Amazon MSK cluster.

-> **Note:** This resource manages _provisioned_ clusters. To manage a _serverless_ Amazon MSK cluster, use the [`aws_msk_serverless_cluster`](/docs/providers/aws/r/msk_serverless_cluster.html) resource.

## Example Usage

### Basic

```terraform
resource "aws_vpc" "vpc" {
  cidr_block = "192.168.0.0/22"
}

data "aws_availability_zones" "azs" {
  state = "available"
}

resource "aws_subnet" "subnet_az1" {
  availability_zone = data.aws_availability_zones.azs.names[0]
  cidr_block        = "192.168.0.0/24"
  vpc_id            = aws_vpc.vpc.id
}

resource "aws_subnet" "subnet_az2" {
  availability_zone = data.aws_availability_zones.azs.names[1]
  cidr_block        = "192.168.1.0/24"
  vpc_id            = aws_vpc.vpc.id
}

resource "aws_subnet" "subnet_az3" {
  availability_zone = data.aws_availability_zones.azs.names[2]
  cidr_block        = "192.168.2.0/24"
  vpc_id            = aws_vpc.vpc.id
}

resource "aws_security_group" "sg" {
  vpc_id = aws_vpc.vpc.id
}

resource "aws_kms_key" "kms" {
  description = "example"
}

resource "aws_cloudwatch_log_group" "test" {
  name = "msk_broker_logs"
}

resource "aws_s3_bucket" "bucket" {
  bucket = "msk-broker-logs-bucket"
}

resource "aws_s3_bucket_acl" "bucket_acl" {
  bucket = aws_s3_bucket.bucket.id
  acl    = "private"
}

data "aws_iam_policy_document" "assume_role" {
  statement {
    effect = "Allow"

    principals {
      type        = "Service"
      identifiers = ["firehose.amazonaws.com"]
    }

    actions = ["sts:AssumeRole"]
  }
}

resource "aws_iam_role" "firehose_role" {
  name               = "firehose_test_role"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_kinesis_firehose_delivery_stream" "test_stream" {
  name        = "terraform-kinesis-firehose-msk-broker-logs-stream"
  destination = "extended_s3"

  extended_s3_configuration {
    role_arn   = aws_iam_role.firehose_role.arn
    bucket_arn = aws_s3_bucket.bucket.arn
  }

  tags = {
    LogDeliveryEnabled = "placeholder"
  }

  lifecycle {
    ignore_changes = [
      tags["LogDeliveryEnabled"],
    ]
  }
}

resource "aws_msk_cluster" "example" {
  cluster_name           = "example"
  kafka_version          = "3.8.x"
  number_of_broker_nodes = 3

  broker_node_group_info {
    instance_type = "kafka.m5.large"
    client_subnets = [
      aws_subnet.subnet_az1.id,
      aws_subnet.subnet_az2.id,
      aws_subnet.subnet_az3.id,
    ]
    storage_info {
      ebs_storage_info {
        volume_size = 1000
      }
    }
    security_groups = [aws_security_group.sg.id]
  }

  encryption_info {
    encryption_at_rest_kms_key_arn = aws_kms_key.kms.arn
  }

  open_monitoring {
    prometheus {
      jmx_exporter {
        enabled_in_broker = true
      }
      node_exporter {
        enabled_in_broker = true
      }
    }
  }

  logging_info {
    broker_logs {
      cloudwatch_logs {
        enabled   = true
        log_group = aws_cloudwatch_log_group.test.name
      }
      firehose {
        enabled         = true
        delivery_stream = aws_kinesis_firehose_delivery_stream.test_stream.name
      }
      s3 {
        enabled = true
        bucket  = aws_s3_bucket.bucket.id
        prefix  = "logs/msk-"
      }
    }
  }

  tags = {
    foo = "bar"
  }
}

output "zookeeper_connect_string" {
  value = aws_msk_cluster.example.zookeeper_connect_string
}

output "bootstrap_brokers_tls" {
  description = "TLS connection host:port pairs"
  value       = aws_msk_cluster.example.bootstrap_brokers_tls
}
```

### With volume_throughput argument

```terraform
resource "aws_msk_cluster" "example" {
  cluster_name           = "example"
  kafka_version          = "3.8.x"
  number_of_broker_nodes = 3

  broker_node_group_info {
    instance_type = "kafka.m5.4xlarge"
    client_subnets = [
      aws_subnet.subnet_az1.id,
      aws_subnet.subnet_az2.id,
      aws_subnet.subnet_az3.id,
    ]
    storage_info {
      ebs_storage_info {
        provisioned_throughput {
          enabled           = true
          volume_throughput = 250
        }
        volume_size = 1000
      }
    }
    security_groups = [aws_security_group.sg.id]
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `broker_node_group_info` - (Required) Configuration block for the broker nodes of the Kafka cluster. See [`broker_node_group_info` Block](#broker_node_group_info-block) below.
* `client_authentication` - (Optional) Configuration block for specifying a client authentication. See [`client_authentication` Block](#client_authentication-block) below.
* `cluster_name` - (Required) Name of the MSK cluster.
* `configuration_info` - (Optional) Configuration block for specifying an MSK Configuration to attach to Kafka brokers. See [`configuration_info` Block](#configuration_info-block) below.
* `encryption_info` - (Optional) Configuration block for specifying encryption. See [`encryption_info` Block](#encryption_info-block) below.
* `enhanced_monitoring` - (Optional) Desired enhanced MSK CloudWatch monitoring level. See [Monitoring Amazon MSK with Amazon CloudWatch](https://docs.aws.amazon.com/msk/latest/developerguide/monitoring.html).
* `kafka_version` - (Required) Desired Kafka software version.
* `logging_info` - (Optional) Configuration block for streaming broker logs to Cloudwatch/S3/Kinesis Firehose. See [`logging_info` Block](#logging_info-block) below.
* `number_of_broker_nodes` - (Required) Desired total number of broker nodes in the kafka cluster. It must be a multiple of the number of specified client subnets.
* `open_monitoring` - (Optional) Configuration block for JMX and Node monitoring for the MSK cluster. See [`open_monitoring` Block](#open_monitoring-block) below.
* `rebalancing` - (Optional) Configuration block for intelligent rebalancing. See [`rebalancing` Block](#rebalancing-block) below. Only applicable to MSK Provisioned clusters with Express brokers.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `storage_mode` - (Optional) Controls storage mode for supported storage tiers. Valid values are: `LOCAL` or `TIERED`.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `broker_node_group_info` Block

* `az_distribution` - (Optional) Distribution of broker nodes across availability zones ([documentation](https://docs.aws.amazon.com/msk/1.0/apireference/clusters.html#clusters-model-brokerazdistribution)). Currently, the only valid value is `DEFAULT`.
* `client_subnets` - (Required) List of subnets to connect to in client VPC ([documentation](https://docs.aws.amazon.com/msk/1.0/apireference/clusters.html#clusters-prop-brokernodegroupinfo-clientsubnets)).
* `connectivity_info` - (Optional) Information about the cluster access configuration. See [`connectivity_info` Block](#connectivity_info-block) below. For security reasons, you can't turn on public access while creating an MSK cluster. However, you can update an existing cluster to make it publicly accessible. You can also create a new cluster and then update it to make it publicly accessible ([documentation](https://docs.aws.amazon.com/msk/latest/developerguide/public-access.html)).
* `instance_type` - (Required) Instance type to use for the kafka brokers. For example, `kafka.m5.large`. ([Pricing info](https://aws.amazon.com/msk/pricing/))
* `security_groups` - (Required) List of the security groups to associate with the elastic network interfaces to control who can communicate with the cluster.
* `storage_info` - (Optional) Configuration block that contains information about storage volumes attached to MSK broker nodes. See [`storage_info` Block](#storage_info-block) below. This block must not be specified when an Express instance type is specified for `instance_type`.

### `connectivity_info` Block

* `network_type` - (Optional) Network type of the cluster. Valid values are: `IPV4` or `DUAL`. Default value: `IPV4`. Only updating from `IPV4` to `DUAL` is allowed.
* `public_access` - (Optional) Access control settings for brokers. See [`public_access` Block](#public_access-block) below.
* `vpc_connectivity` - (Optional) VPC connectivity access control for brokers. See [`vpc_connectivity` Block](#vpc_connectivity-block) below.

### `public_access` Block

* `type` - (Optional) Public access type. Valid values: `DISABLED`, `SERVICE_PROVIDED_EIPS`.

### `vpc_connectivity` Block

* `client_authentication` - (Optional) Client authentication information for VPC connectivity. See [`vpc_connectivity.client_authentication` Block](#vpc_connectivityclient_authentication-block) below.

### `vpc_connectivity.client_authentication` Block

* `sasl` - (Optional) SASL authentication type details for VPC connectivity. See [`vpc_connectivity.client_authentication.sasl` Block](#vpc_connectivityclient_authenticationsasl-block) below.
* `tls` - (Optional) Whether to enable TLS authentication for VPC connectivity.

### `vpc_connectivity.client_authentication.sasl` Block

* `iam` - (Optional) Whether to enable SASL/IAM authentication for VPC connectivity.
* `scram` - (Optional) Whether to enable SASL/SCRAM authentication for VPC connectivity.

### `storage_info` Block

* `ebs_storage_info` - (Optional) Configuration block that contains EBS volume information. See [`ebs_storage_info` Block](#ebs_storage_info-block) below.

### `ebs_storage_info` Block

* `provisioned_throughput` - (Optional) Configuration block that contains EBS volume provisioned throughput information. To provision storage throughput, you must choose broker type kafka.m5.4xlarge or larger. See [`provisioned_throughput` Block](#provisioned_throughput-block) below.
* `volume_size` - (Optional) Size in GiB of the EBS volume for the data drive on each broker node. Minimum value of `1` and maximum value of `16384`.

### `provisioned_throughput` Block

* `enabled` - (Optional) Whether provisioned throughput is enabled or not. Default value: `false`.
* `volume_throughput` - (Optional) Throughput value of the EBS volumes for the data drive on each kafka broker node in MiB per second. The minimum value is `250`. The maximum value varies between broker type. You can refer to the valid values for the maximum volume throughput at the following [documentation on throughput bottlenecks](https://docs.aws.amazon.com/msk/latest/developerguide/msk-provision-throughput.html#throughput-bottlenecks).

### `client_authentication` Block

* `sasl` - (Optional) Configuration block for specifying SASL client authentication. See [`sasl` Block](#sasl-block) below.
* `tls` - (Optional) Configuration block for specifying TLS client authentication. See [`tls` Block](#tls-block) below.
* `unauthenticated` - (Optional) Whether to enable unauthenticated access.

### `sasl` Block

* `iam` - (Optional) Whether to enable IAM client authentication. Defaults to `false`.
* `scram` - (Optional) Whether to enable SCRAM client authentication via AWS Secrets Manager. Defaults to `false`.

### `tls` Block

* `certificate_authority_arns` - (Optional) List of ACM Certificate Authority ARNs.

### `configuration_info` Block

* `arn` - (Required) ARN of the MSK Configuration to use in the cluster.
* `revision` - (Required) Revision of the MSK Configuration to use in the cluster.

### `encryption_info` Block

* `encryption_at_rest_kms_key_arn` - (Optional) KMS key short ID or ARN (it will always output an ARN) to use for encrypting your data at rest. If no key is specified, an AWS managed KMS ('aws/msk' managed service) key will be used for encrypting the data at rest.
* `encryption_in_transit` - (Optional) Configuration block to specify encryption in transit. See [`encryption_in_transit` Block](#encryption_in_transit-block) below.

### `encryption_in_transit` Block

* `client_broker` - (Optional) Encryption setting for data in transit between clients and brokers. Valid values: `TLS`, `TLS_PLAINTEXT`, and `PLAINTEXT`. Default value is `TLS`.
* `in_cluster` - (Optional) Whether data communication among broker nodes is encrypted. Default value: `true`.

### `open_monitoring` Block

* `prometheus` - (Required) Configuration block for Prometheus settings for open monitoring. See [`prometheus` Block](#prometheus-block) below.

### `prometheus` Block

* `jmx_exporter` - (Optional) Configuration block for JMX Exporter. See [`jmx_exporter` Block](#jmx_exporter-block) below.
* `node_exporter` - (Optional) Configuration block for Node Exporter. See [`node_exporter` Block](#node_exporter-block) below.

### `jmx_exporter` Block

* `enabled_in_broker` - (Required) Whether to enable or disable the JMX Exporter.

### `node_exporter` Block

* `enabled_in_broker` - (Required) Whether to enable or disable the Node Exporter.

### `logging_info` Block

* `broker_logs` - (Required) Configuration block for Broker Logs settings for logging info. See [`broker_logs` Block](#broker_logs-block) below.

### `broker_logs` Block

* `cloudwatch_logs` - (Optional) Configuration block for CloudWatch Logs settings. See [`cloudwatch_logs` Block](#cloudwatch_logs-block) below.
* `firehose` - (Optional) Configuration block for Kinesis Data Firehose settings. See [`firehose` Block](#firehose-block) below.
* `s3` - (Optional) Configuration block for S3 settings. See [`s3` Block](#s3-block) below.

### `cloudwatch_logs` Block

* `enabled` - (Required) Whether to enable or disable streaming broker logs to CloudWatch Logs.
* `log_group` - (Optional) Name of the CloudWatch Log Group to deliver logs to.

### `firehose` Block

* `delivery_stream` - (Optional) Name of the Kinesis Data Firehose delivery stream to deliver logs to.
* `enabled` - (Required) Whether to enable or disable streaming broker logs to Kinesis Data Firehose.

### `s3` Block

* `bucket` - (Optional) Name of the S3 bucket to deliver logs to.
* `enabled` - (Required) Whether to enable or disable streaming broker logs to S3.
* `prefix` - (Optional) Prefix to append to the folder name.

### `rebalancing` Block

* `status` - (Required) Status of intelligent rebalancing. Valid values: `ACTIVE`, `PAUSED`. Default is `ACTIVE` for new Express-based clusters.

~> **NOTE:** Intelligent rebalancing is only available for MSK Provisioned clusters with Express brokers. When enabled, you cannot use third-party rebalancing tools such as Cruise Control. See [AWS MSK Intelligent Rebalancing](https://docs.aws.amazon.com/msk/latest/developerguide/intelligent-rebalancing.html) for more information.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the MSK cluster.
* `bootstrap_brokers` - Comma separated list of one or more hostname:port pairs of kafka brokers suitable to bootstrap connectivity to the kafka cluster. Contains a value if `encryption_info.0.encryption_in_transit.0.client_broker` is set to `PLAINTEXT` or `TLS_PLAINTEXT`. The resource sorts values alphabetically. AWS may not always return all endpoints so this value is not guaranteed to be stable across applies.
* `bootstrap_brokers_ipv6` - One or more IPv6 DNS names (or IP addresses) and plaintext port pairs. For example, `2001:db8:1234:1a00:*:80,2001:db8:1234:1a02:*:80,2001:db8:1234:1a04:*:80`. This attribute will have a value if the cluster is configured with `broker_node_group_info.0.connectivity_info.0.network_type` set to `DUAL` and `encryption_info.0.encryption_in_transit.0.client_broker` is set to `PLAINTEXT` or `TLS_PLAINTEXT`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_public_sasl_iam` - One or more DNS names (or IP addresses) and SASL IAM port pairs. For example, `b-1-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9198,b-2-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9198,b-3-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9198`. This attribute will have a value if `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS` and `client_authentication.0.sasl.0.iam` is set to `true` and `broker_node_group_info.0.connectivity_info.0.public_access.0.type` is set to `SERVICE_PROVIDED_EIPS` and the cluster fulfill all other requirements for public access. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_public_sasl_scram` - One or more DNS names (or IP addresses) and SASL SCRAM port pairs. For example, `b-1-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9196,b-2-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9196,b-3-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9196`. This attribute will have a value if `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS` and `client_authentication.0.sasl.0.scram` is set to `true` and `broker_node_group_info.0.connectivity_info.0.public_access.0.type` is set to `SERVICE_PROVIDED_EIPS` and the cluster fulfill all other requirements for public access. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_public_tls` - One or more DNS names (or IP addresses) and TLS port pairs. For example, `b-1-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9194,b-2-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9194,b-3-public.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9194`. This attribute will have a value if `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS` and `broker_node_group_info.0.connectivity_info.0.public_access.0.type` is set to `SERVICE_PROVIDED_EIPS` and the cluster fulfill all other requirements for public access. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_sasl_iam` - One or more DNS names (or IP addresses) and SASL IAM port pairs. For example, `b-1.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9098,b-2.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9098,b-3.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9098`. This attribute will have a value if `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS` and `client_authentication.0.sasl.0.iam` is set to `true`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_sasl_iam_ipv6` - One or more IPv6 DNS names (or IP addresses) and SASL IAM port pairs. This attribute will have a value if the cluster is configured with `broker_node_group_info.0.connectivity_info.0.network_type` set to `DUAL` and `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS` and `client_authentication.0.sasl.0.iam` is set to `true`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_sasl_scram` - One or more DNS names (or IP addresses) and SASL SCRAM port pairs. For example, `b-1.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9096,b-2.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9096,b-3.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9096`. This attribute will have a value if `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS` and `client_authentication.0.sasl.0.scram` is set to `true`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_sasl_scram_ipv6` - One or more IPv6 DNS names (or IP addresses) and SASL SCRAM port pairs. This attribute will have a value if the cluster is configured with `broker_node_group_info.0.connectivity_info.0.network_type` set to `DUAL` and `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS` and `client_authentication.0.sasl.0.scram` is set to `true`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_tls` - One or more DNS names (or IP addresses) and TLS port pairs. For example, `b-1.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9094,b-2.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9094,b-3.exampleClusterName.abcde.c2.kafka.us-east-1.amazonaws.com:9094`. This attribute will have a value if `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_tls_ipv6` - One or more IPv6 DNS names (or IP addresses) and TLS port pairs. This attribute will have a value if the cluster is configured with `broker_node_group_info.0.connectivity_info.0.network_type` set to `DUAL` and `encryption_info.0.encryption_in_transit.0.client_broker` is set to `TLS_PLAINTEXT` or `TLS`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_vpc_connectivity_sasl_iam` - One or more DNS names (or IP addresses) and SASL IAM port pairs for VPC connectivity. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_vpc_connectivity_sasl_scram` - One or more DNS names (or IP addresses) and SASL SCRAM port pairs for VPC connectivity. AWS may not always return all endpoints so the values may not be stable across applies.
* `bootstrap_brokers_vpc_connectivity_tls` - One or more DNS names (or IP addresses) and TLS port pairs for VPC connectivity. AWS may not always return all endpoints so the values may not be stable across applies.
* `cluster_uuid` - UUID of the MSK cluster, for use in IAM policies.
* `current_version` - Current version of the MSK Cluster used for updates, e.g., `K13V1IB3VIYZZH`
* `customer_action_status` - Status indicating whether Amazon MSK requires customer action for the cluster. Valid values are `NONE`, `ACTION_RECOMMENDED`, and `CRITICAL_ACTION_REQUIRED`.
* `encryption_info.0.encryption_at_rest_kms_key_arn` - ARN of the KMS key used for encryption at rest of the broker data volumes.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `zookeeper_connect_string` - Comma separated list of one or more hostname:port pairs to use to connect to the Apache Zookeeper cluster. The returned values are sorted alphabetically. The AWS API may not return all endpoints, so this value is not guaranteed to be stable across applies.
* `zookeeper_connect_string_tls` - Comma separated list of one or more hostname:port pairs to use to connect to the Apache Zookeeper cluster via TLS. The returned values are sorted alphabetically. The AWS API may not return all endpoints, so this value is not guaranteed to be stable across applies.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `120m`)
* `update` - (Default `120m`)
Note that the `update` timeout is used separately for `storage_info`, `instance_type`, `number_of_broker_nodes`, `configuration_info`, `kafka_version` and monitoring and logging update timeouts.
* `delete` - (Default `120m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_msk_cluster.example
  identity = {
    arn = "arn:aws:kafka:us-west-2:123456789012:cluster/example/279c0212-d057-4dba-9aa9-1c4e5a25bfc7-3"
  }
}

resource "aws_msk_cluster" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the MSK cluster.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import MSK cluster using the cluster ARN. For example:

```terraform
import {
  to = aws_msk_cluster.example
  id = "arn:aws:kafka:us-west-2:123456789012:cluster/example/279c0212-d057-4dba-9aa9-1c4e5a25bfc7-3"
}
```

Using `terraform import`, import MSK cluster using the cluster ARN. For example:

```console
% terraform import aws_msk_cluster.example arn:aws:kafka:us-west-2:123456789012:cluster/example/279c0212-d057-4dba-9aa9-1c4e5a25bfc7-3
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `kafka:DescribeCluster`
- `kafka:GetBootstrapBrokers`
- `kafka:ListTagsForResource`

### Write (`apply`)

- `kafka:CreateCluster`
- `kafka:DeleteCluster`
- `kafka:DescribeCluster`
- `kafka:DescribeClusterOperation`
- `kafka:DescribeClusterV2`
- `kafka:GetBootstrapBrokers`
- `kafka:ListTagsForResource`
- `kafka:TagResource`
- `kafka:UntagResource`
- `kafka:UpdateBrokerCount`
- `kafka:UpdateBrokerStorage`
- `kafka:UpdateBrokerType`
- `kafka:UpdateClusterConfiguration`
- `kafka:UpdateClusterKafkaVersion`
- `kafka:UpdateConnectivity`
- `kafka:UpdateMonitoring`
- `kafka:UpdateRebalancing`
- `kafka:UpdateSecurity`
- `kafka:UpdateStorage`
