---
subcategory: "App Mesh"
layout: "aws"
page_title: "AWS: aws_appmesh_virtual_gateway"
description: |-
  Provides an AWS App Mesh virtual gateway resource.
---

# Resource: aws_appmesh_virtual_gateway

Provides an AWS App Mesh virtual gateway resource.

## Example Usage

### Basic

```terraform
resource "aws_appmesh_virtual_gateway" "example" {
  name      = "example-virtual-gateway"
  mesh_name = "example-service-mesh"

  spec {
    listener {
      port_mapping {
        port     = 8080
        protocol = "http"
      }
    }
  }

  tags = {
    Environment = "test"
  }
}
```

### Access Logs and TLS

```terraform
resource "aws_appmesh_virtual_gateway" "example" {
  name      = "example-virtual-gateway"
  mesh_name = "example-service-mesh"

  spec {
    listener {
      port_mapping {
        port     = 8080
        protocol = "http"
      }

      tls {
        certificate {
          acm {
            certificate_arn = aws_acm_certificate.example.arn
          }
        }

        mode = "STRICT"
      }
    }

    logging {
      access_log {
        file {
          path = "/var/log/access.log"
        }
      }
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `mesh_name` - (Required) Name of the service mesh in which to create the virtual gateway. Must be between 1 and 255 characters in length.
* `mesh_owner` - (Optional) AWS account ID of the service mesh's owner. Defaults to the account ID the [AWS provider](/docs/providers/aws/index.html) is currently connected to.
* `name` - (Required) Name to use for the virtual gateway. Must be between 1 and 255 characters in length.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `spec` - (Required) Virtual gateway specification to apply.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `spec` Block

* `backend_defaults` - (Optional) Defaults for backends. See [`backend_defaults` Block](#backend_defaults-block) for details.
* `listener` - (Required) Listeners that the mesh endpoint is expected to receive inbound traffic from. You can specify one listener. See [`listener` Block](#listener-block) for details.
* `logging` - (Optional) Inbound and outbound access logging information for the virtual gateway. See [`logging` Block](#logging-block) for details.

### `backend_defaults` Block

* `client_policy` - (Optional) Default client policy for virtual gateway backends. See [`client_policy` Block](#client_policy-block) for details.

### `client_policy` Block

* `tls` - (Optional) TLS client policy. See [`spec.backend_defaults.client_policy.tls` Block](#specbackend_defaultsclient_policytls-block) for details.

### `spec.backend_defaults.client_policy.tls` Block

* `certificate` (Optional) Virtual gateway's client's TLS certificate.
* `enforce` - (Optional) Whether the policy is enforced. Default is `true`.
* `ports` - (Optional) One or more ports that the policy is enforced for.
* `validation` - (Required) TLS validation context.

### `spec.backend_defaults.client_policy.tls.certificate` Block

* `file` - (Optional) Local file certificate.
* `sds` - (Optional) [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate.

### `spec.backend_defaults.client_policy.tls.certificate.file` Block

* `certificate_chain` - (Required) Certificate chain for the certificate.
* `private_key` - (Required) Private key for a certificate stored on the file system of the mesh endpoint that the proxy is running on.

### `spec.backend_defaults.client_policy.tls.certificate.sds` Block

* `secret_name` - (Required) Name of the secret secret requested from the Secret Discovery Service provider representing TLS materials like a certificate or certificate chain.

### `spec.backend_defaults.client_policy.tls.validation` Block

* `subject_alternative_names` - (Optional) SANs for a virtual gateway's listener's TLS validation context.
* `trust` - (Required) TLS validation context trust.

### `spec.backend_defaults.client_policy.tls.validation.subject_alternative_names` Block

* `match` - (Required) Criteria for determining a SAN's match.

### `spec.backend_defaults.client_policy.tls.validation.subject_alternative_names.match` Block

* `exact` - (Required) Values sent must match the specified values exactly.

### `spec.backend_defaults.client_policy.tls.validation.trust` Block

* `acm` - (Optional) TLS validation context trust for an AWS Certificate Manager (ACM) certificate.
* `file` - (Optional) TLS validation context trust for a local file certificate.
* `sds` - (Optional) TLS validation context trust for a [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate.

### `spec.backend_defaults.client_policy.tls.validation.trust.acm` Block

* `certificate_authority_arns` - (Required) One or more ACM ARNs.

### `spec.backend_defaults.client_policy.tls.validation.trust.file` Block

* `certificate_chain` - (Required) Certificate trust chain for a certificate stored on the file system of the mesh endpoint that the proxy is running on. Must be between 1 and 255 characters in length.

### `spec.backend_defaults.client_policy.tls.validation.trust.sds` Block

* `secret_name` - (Required) Name of the secret for a virtual gateway's TLS Secret Discovery Service validation context trust.

### `listener` Block

* `connection_pool` - (Optional) Connection pool information for the listener. See [`connection_pool` Block](#connection_pool-block) for details.
* `health_check` - (Optional) Health check information for the listener. See [`health_check` Block](#health_check-block) for details.
* `port_mapping` - (Required) Port mapping information for the listener. See [`port_mapping` Block](#port_mapping-block) for details.
* `tls` - (Optional) TLS properties for the listener. See [`spec.listener.tls` Block](#speclistenertls-block) for details.

### `logging` Block

* `access_log` - (Optional) Access log configuration for a virtual gateway. See [`access_log` Block](#access_log-block) for details.

### `access_log` Block

* `file` - (Optional) File object to send virtual gateway access logs to. See [`spec.logging.access_log.file` Block](#specloggingaccess_logfile-block) for details.

### `spec.logging.access_log.file` Block

* `format` - (Optional) Specified format for the logs. See [`format` Block](#format-block) for details.
* `path` - (Required) File path to write access logs to. You can use `/dev/stdout` to send access logs to standard out. Must be between 1 and 255 characters in length.

### `format` Block

* `json` - (Optional) Logging format for JSON. See [`json` Block](#json-block) for details.
* `text` - (Optional) Logging format for text. Must be between 1 and 1000 characters in length.

### `json` Block

* `key` - (Required) Specified key for the JSON. Must be between 1 and 100 characters in length.
* `value` - (Required) Specified value for the JSON. Must be between 1 and 100 characters in length.

### `port_mapping` Block

* `port` - (Required) Port used for the port mapping.
* `protocol` - (Required) Protocol used for the port mapping. Valid values are `http`, `http2`, and `grpc`.

### `connection_pool` Block

* `grpc` - (Optional) Connection pool information for gRPC listeners. See [`grpc` Block](#grpc-block) for details.
* `http` - (Optional) Connection pool information for HTTP listeners. See [`http` Block](#http-block) for details.
* `http2` - (Optional) Connection pool information for HTTP2 listeners. See [`http2` Block](#http2-block) for details.

#### `grpc` Block

* `max_requests` - (Required) Maximum number of inflight requests Envoy can concurrently support across hosts in upstream cluster. Minimum value of `1`.

#### `http` Block

* `max_connections` - (Required) Maximum number of outbound TCP connections Envoy can establish concurrently with all hosts in upstream cluster. Minimum value of `1`.
* `max_pending_requests` - (Optional) Number of overflowing requests after `max_connections` Envoy will queue to upstream cluster. Minimum value of `1`.

#### `http2` Block

* `max_requests` - (Required) Maximum number of inflight requests Envoy can concurrently support across hosts in upstream cluster. Minimum value of `1`.

### `health_check` Block

* `healthy_threshold` - (Required) Number of consecutive successful health checks that must occur before declaring listener healthy.
* `interval_millis` - (Required) Time period in milliseconds between each health check execution.
* `path` - (Optional) Destination path for the health check request. This is only required if the specified protocol is `http` or `http2`.
* `port` - (Optional) Destination port for the health check request. This port must match the port defined in the `port_mapping` for the listener.
* `protocol` - (Required) Protocol for the health check request. Valid values are `http`, `http2`, and `grpc`.
* `timeout_millis` - (Required) Amount of time to wait when receiving a response from the health check, in milliseconds.
* `unhealthy_threshold` - (Required) Number of consecutive failed health checks that must occur before declaring a virtual gateway unhealthy.

### `spec.listener.tls` Block

* `certificate` - (Required) Listener's TLS certificate.
* `mode` - (Required) Listener's TLS mode. Valid values: `DISABLED`, `PERMISSIVE`, `STRICT`.
* `validation`- (Optional) Listener's TLS validation context.

### `spec.listener.tls.certificate` Block

* `acm` - (Optional) AWS Certificate Manager (ACM) certificate.
* `file` - (Optional) Local file certificate.
* `sds` - (Optional) [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate.

### `spec.listener.tls.certificate.acm` Block

* `certificate_arn` - (Required) ARN for the certificate.

### `spec.listener.tls.certificate.file` Block

* `certificate_chain` - (Required) Certificate chain for the certificate. Must be between 1 and 255 characters in length.
* `private_key` - (Required) Private key for a certificate stored on the file system of the mesh endpoint that the proxy is running on. Must be between 1 and 255 characters in length.

### `spec.listener.tls.certificate.sds` Block

* `secret_name` - (Required) Name of the secret secret requested from the Secret Discovery Service provider representing TLS materials like a certificate or certificate chain.

### `spec.listener.tls.validation` Block

* `subject_alternative_names` - (Optional) SANs for a virtual gateway's listener's TLS validation context.
* `trust` - (Required) TLS validation context trust.

### `spec.listener.tls.validation.subject_alternative_names` Block

* `match` - (Required) Criteria for determining a SAN's match.

### `spec.listener.tls.validation.subject_alternative_names.match` Block

* `exact` - (Required) Values sent must match the specified values exactly.

### `spec.listener.tls.validation.trust` Block

* `file` - (Optional) TLS validation context trust for a local file certificate.
* `sds` - (Optional) TLS validation context trust for a [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate.

### `spec.listener.tls.validation.trust.file` Block

* `certificate_chain` - (Required) Certificate trust chain for a certificate stored on the file system of the mesh endpoint that the proxy is running on. Must be between 1 and 255 characters in length.

### `spec.listener.tls.validation.trust.sds` Block

* `secret_name` - (Required) Name of the secret for a virtual gateway's TLS Secret Discovery Service validation context trust.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the virtual gateway.
* `created_date` - Creation date of the virtual gateway.
* `id` - ID of the virtual gateway.
* `last_updated_date` - Last update date of the virtual gateway.
* `resource_owner` - Resource owner's AWS account ID.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import App Mesh virtual gateway using `mesh_name` together with the virtual gateway's `name`. For example:

```terraform
import {
  to = aws_appmesh_virtual_gateway.example
  id = "mesh/gw1"
}
```

Using `terraform import`, import App Mesh virtual gateway using `mesh_name` together with the virtual gateway's `name`. For example:

```console
% terraform import aws_appmesh_virtual_gateway.example mesh/gw1
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `appmesh:DescribeVirtualGateway`
- `appmesh:ListTagsForResource`

### Write (`apply`)

- `appmesh:CreateVirtualGateway`
- `appmesh:DeleteVirtualGateway`
- `appmesh:DescribeVirtualGateway`
- `appmesh:ListTagsForResource`
- `appmesh:TagResource`
- `appmesh:UntagResource`
- `appmesh:UpdateVirtualGateway`
