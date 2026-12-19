---
subcategory: "App Mesh"
layout: "aws"
page_title: "AWS: aws_appmesh_virtual_node"
description: |-
  Provides an AWS App Mesh virtual node resource.
---

# Resource: aws_appmesh_virtual_node

Provides an AWS App Mesh virtual node resource.

~> **Note:** Because of backward incompatible API changes ([see issue](https://github.com/awslabs/aws-app-mesh-examples/issues/92)), resource definitions created with provider versions earlier than v2.3.0 must be modified: rename the `service_name` attribute of the `dns` object to `hostname`; replace the `backends` attribute of the `spec` object with one or more `backend` configuration blocks, setting `virtual_service_name` to the name of the service. Existing Terraform state is automatically migrated.

## Example Usage

### Basic

```terraform
resource "aws_appmesh_virtual_node" "serviceb1" {
  name      = "serviceBv1"
  mesh_name = aws_appmesh_mesh.simple.id

  spec {
    backend {
      virtual_service {
        virtual_service_name = "servicea.simpleapp.local"
      }
    }

    listener {
      port_mapping {
        port     = 8080
        protocol = "http"
      }
    }

    service_discovery {
      dns {
        hostname = "serviceb.simpleapp.local"
      }
    }
  }
}
```

### AWS Cloud Map Service Discovery

```terraform
resource "aws_service_discovery_http_namespace" "example" {
  name = "example-ns"
}

resource "aws_appmesh_virtual_node" "serviceb1" {
  name      = "serviceBv1"
  mesh_name = aws_appmesh_mesh.simple.id

  spec {
    backend {
      virtual_service {
        virtual_service_name = "servicea.simpleapp.local"
      }
    }

    listener {
      port_mapping {
        port     = 8080
        protocol = "http"
      }
    }

    service_discovery {
      aws_cloud_map {
        attributes = {
          stack = "blue"
        }

        service_name   = "serviceb1"
        namespace_name = aws_service_discovery_http_namespace.example.name
      }
    }
  }
}
```

### Listener Health Check

```terraform
resource "aws_appmesh_virtual_node" "serviceb1" {
  name      = "serviceBv1"
  mesh_name = aws_appmesh_mesh.simple.id

  spec {
    backend {
      virtual_service {
        virtual_service_name = "servicea.simpleapp.local"
      }
    }

    listener {
      port_mapping {
        port     = 8080
        protocol = "http"
      }

      health_check {
        protocol            = "http"
        path                = "/ping"
        healthy_threshold   = 2
        unhealthy_threshold = 2
        timeout_millis      = 2000
        interval_millis     = 5000
      }
    }

    service_discovery {
      dns {
        hostname = "serviceb.simpleapp.local"
      }
    }
  }
}
```

### Logging

```terraform
resource "aws_appmesh_virtual_node" "serviceb1" {
  name      = "serviceBv1"
  mesh_name = aws_appmesh_mesh.simple.id

  spec {
    backend {
      virtual_service {
        virtual_service_name = "servicea.simpleapp.local"
      }
    }

    listener {
      port_mapping {
        port     = 8080
        protocol = "http"
      }
    }

    service_discovery {
      dns {
        hostname = "serviceb.simpleapp.local"
      }
    }

    logging {
      access_log {
        file {
          path = "/dev/stdout"
        }
      }
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `mesh_name` - (Required) Name of the service mesh in which to create the virtual node. Must be between 1 and 255 characters in length.
* `mesh_owner` - (Optional) AWS account ID of the service mesh's owner. Defaults to the account ID the [AWS provider](/docs/providers/aws/index.html) is currently connected to.
* `name` - (Required) Name to use for the virtual node. Must be between 1 and 255 characters in length.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `spec` - (Required) Virtual node specification to apply. See [`spec` Block](#spec-block) for details.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `spec` Block

* `backend` - (Optional) Backends to which the virtual node is expected to send outbound traffic. See [`spec.backend` Block](#specbackend-block) for details.
* `backend_defaults` - (Optional) Defaults for backends. See [`spec.backend_defaults` Block](#specbackend_defaults-block) for details.
* `listener` - (Optional) Listeners from which the virtual node is expected to receive inbound traffic. See [`spec.listener` Block](#speclistener-block) for details.
* `logging` - (Optional) Inbound and outbound access logging information for the virtual node. See [`spec.logging` Block](#speclogging-block) for details.
* `service_discovery` - (Optional) Service discovery information for the virtual node. See [`spec.service_discovery` Block](#specservice_discovery-block) for details.

### `spec.backend` Block

* `virtual_service` - (Required) Virtual service to use as a backend for a virtual node. See [`spec.backend.virtual_service` Block](#specbackendvirtual_service-block) for details.

### `spec.backend.virtual_service` Block

* `client_policy` - (Optional) Client policy for the backend. See [`spec.backend.virtual_service.client_policy` Block](#specbackendvirtual_serviceclient_policy-block) for details.
* `virtual_service_name` - (Required) Name of the virtual service that is acting as a virtual node backend. Must be between 1 and 255 characters in length.

### `spec.backend.virtual_service.client_policy` Block

* `tls` - (Optional) TLS client policy. See [`spec.backend.virtual_service.client_policy.tls` Block](#specbackendvirtual_serviceclient_policytls-block) for details.

### `spec.backend.virtual_service.client_policy.tls` Block

* `certificate` - (Optional) Virtual node's client's TLS certificate. See [`spec.backend.virtual_service.client_policy.tls.certificate` Block](#specbackendvirtual_serviceclient_policytlscertificate-block) for details.
* `enforce` - (Optional) Whether the policy is enforced. Default is `true`.
* `ports` - (Optional) One or more ports that the policy is enforced for.
* `validation` - (Required) TLS validation context. See [`spec.backend.virtual_service.client_policy.tls.validation` Block](#specbackendvirtual_serviceclient_policytlsvalidation-block) for details.

### `spec.backend.virtual_service.client_policy.tls.certificate` Block

* `file` - (Optional) Local file certificate. See [`spec.backend.virtual_service.client_policy.tls.certificate.file` Block](#specbackendvirtual_serviceclient_policytlscertificatefile-block) for details.
* `sds` - (Optional) [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate. See [`spec.backend.virtual_service.client_policy.tls.certificate.sds` Block](#specbackendvirtual_serviceclient_policytlscertificatesds-block) for details.

### `spec.backend.virtual_service.client_policy.tls.certificate.file` Block

* `certificate_chain` - (Required) Certificate chain for the certificate.
* `private_key` - (Required) Private key for a certificate stored on the file system of the mesh endpoint that the proxy is running on.

### `spec.backend.virtual_service.client_policy.tls.certificate.sds` Block

* `secret_name` - (Required) Name of the secret secret requested from the Secret Discovery Service provider representing TLS materials like a certificate or certificate chain.

### `spec.backend.virtual_service.client_policy.tls.validation` Block

* `subject_alternative_names` - (Optional) SANs for a TLS validation context. See [`spec.backend.virtual_service.client_policy.tls.validation.subject_alternative_names` Block](#specbackendvirtual_serviceclient_policytlsvalidationsubject_alternative_names-block) for details.
* `trust` - (Required) TLS validation context trust. See [`spec.backend.virtual_service.client_policy.tls.validation.trust` Block](#specbackendvirtual_serviceclient_policytlsvalidationtrust-block) for details.

### `spec.backend.virtual_service.client_policy.tls.validation.subject_alternative_names` Block

* `match` - (Required) Criteria for determining a SAN's match. See [`spec.backend.virtual_service.client_policy.tls.validation.subject_alternative_names.match` Block](#specbackendvirtual_serviceclient_policytlsvalidationsubject_alternative_namesmatch-block) for details.

### `spec.backend.virtual_service.client_policy.tls.validation.subject_alternative_names.match` Block

* `exact` - (Required) Values sent must match the specified values exactly.

### `spec.backend.virtual_service.client_policy.tls.validation.trust` Block

* `acm` - (Optional) TLS validation context trust for an AWS Certificate Manager (ACM) certificate. See [`spec.backend.virtual_service.client_policy.tls.validation.trust.acm` Block](#specbackendvirtual_serviceclient_policytlsvalidationtrustacm-block) for details.
* `file` - (Optional) TLS validation context trust for a local file certificate. See [`spec.backend.virtual_service.client_policy.tls.validation.trust.file` Block](#specbackendvirtual_serviceclient_policytlsvalidationtrustfile-block) for details.
* `sds` - (Optional) TLS validation context trust for a [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate. See [`spec.backend.virtual_service.client_policy.tls.validation.trust.sds` Block](#specbackendvirtual_serviceclient_policytlsvalidationtrustsds-block) for details.

### `spec.backend.virtual_service.client_policy.tls.validation.trust.acm` Block

* `certificate_authority_arns` - (Required) One or more ACM ARNs.

### `spec.backend.virtual_service.client_policy.tls.validation.trust.file` Block

* `certificate_chain` - (Required) Certificate trust chain for a certificate stored on the file system of the virtual node that the proxy is running on. Must be between 1 and 255 characters in length.

### `spec.backend.virtual_service.client_policy.tls.validation.trust.sds` Block

* `secret_name` - (Required) Name of the secret secret requested from the Secret Discovery Service provider representing TLS materials like a certificate or certificate chain.

### `spec.backend_defaults` Block

* `client_policy` - (Optional) Default client policy for virtual service backends. See [`spec.backend_defaults.client_policy` Block](#specbackend_defaultsclient_policy-block) for details.

### `spec.backend_defaults.client_policy` Block

* `tls` - (Optional) TLS client policy. See [`spec.backend_defaults.client_policy.tls` Block](#specbackend_defaultsclient_policytls-block) for details.

### `spec.backend_defaults.client_policy.tls` Block

* `certificate` - (Optional) Virtual node's client's TLS certificate. See [`spec.backend_defaults.client_policy.tls.certificate` Block](#specbackend_defaultsclient_policytlscertificate-block) for details.
* `enforce` - (Optional) Whether the policy is enforced. Default is `true`.
* `ports` - (Optional) One or more ports that the policy is enforced for.
* `validation` - (Required) TLS validation context. See [`spec.backend_defaults.client_policy.tls.validation` Block](#specbackend_defaultsclient_policytlsvalidation-block) for details.

### `spec.backend_defaults.client_policy.tls.certificate` Block

* `file` - (Optional) Local file certificate. See [`spec.backend_defaults.client_policy.tls.certificate.file` Block](#specbackend_defaultsclient_policytlscertificatefile-block) for details.
* `sds` - (Optional) [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate. See [`spec.backend_defaults.client_policy.tls.certificate.sds` Block](#specbackend_defaultsclient_policytlscertificatesds-block) for details.

### `spec.backend_defaults.client_policy.tls.certificate.file` Block

* `certificate_chain` - (Required) Certificate chain for the certificate.
* `private_key` - (Required) Private key for a certificate stored on the file system of the mesh endpoint that the proxy is running on.

### `spec.backend_defaults.client_policy.tls.certificate.sds` Block

* `secret_name` - (Required) Name of the secret secret requested from the Secret Discovery Service provider representing TLS materials like a certificate or certificate chain.

### `spec.backend_defaults.client_policy.tls.validation` Block

* `subject_alternative_names` - (Optional) SANs for a TLS validation context. See [`spec.backend_defaults.client_policy.tls.validation.subject_alternative_names` Block](#specbackend_defaultsclient_policytlsvalidationsubject_alternative_names-block) for details.
* `trust` - (Required) TLS validation context trust. See [`spec.backend_defaults.client_policy.tls.validation.trust` Block](#specbackend_defaultsclient_policytlsvalidationtrust-block) for details.

### `spec.backend_defaults.client_policy.tls.validation.subject_alternative_names` Block

* `match` - (Required) Criteria for determining a SAN's match. See [`spec.backend_defaults.client_policy.tls.validation.subject_alternative_names.match` Block](#specbackend_defaultsclient_policytlsvalidationsubject_alternative_namesmatch-block) for details.

### `spec.backend_defaults.client_policy.tls.validation.subject_alternative_names.match` Block

* `exact` - (Required) Values sent must match the specified values exactly.

### `spec.backend_defaults.client_policy.tls.validation.trust` Block

* `acm` - (Optional) TLS validation context trust for an AWS Certificate Manager (ACM) certificate. See [`spec.backend_defaults.client_policy.tls.validation.trust.acm` Block](#specbackend_defaultsclient_policytlsvalidationtrustacm-block) for details.
* `file` - (Optional) TLS validation context trust for a local file certificate. See [`spec.backend_defaults.client_policy.tls.validation.trust.file` Block](#specbackend_defaultsclient_policytlsvalidationtrustfile-block) for details.
* `sds` - (Optional) TLS validation context trust for a [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate. See [`spec.backend_defaults.client_policy.tls.validation.trust.sds` Block](#specbackend_defaultsclient_policytlsvalidationtrustsds-block) for details.

### `spec.backend_defaults.client_policy.tls.validation.trust.acm` Block

* `certificate_authority_arns` - (Required) One or more ACM ARNs.

### `spec.backend_defaults.client_policy.tls.validation.trust.file` Block

* `certificate_chain` - (Required) Certificate trust chain for a certificate stored on the file system of the virtual node that the proxy is running on. Must be between 1 and 255 characters in length.

### `spec.backend_defaults.client_policy.tls.validation.trust.sds` Block

* `secret_name` - (Required) Name of the secret secret requested from the Secret Discovery Service provider representing TLS materials like a certificate or certificate chain.

### `spec.listener` Block

* `connection_pool` - (Optional) Connection pool information for the listener. See [`spec.listener.connection_pool` Block](#speclistenerconnection_pool-block) for details.
* `health_check` - (Optional) Health check information for the listener. See [`spec.listener.health_check` Block](#speclistenerhealth_check-block) for details.
* `outlier_detection` - (Optional) Outlier detection information for the listener. See [`spec.listener.outlier_detection` Block](#speclisteneroutlier_detection-block) for details.
* `port_mapping` - (Required) Port mapping information for the listener. See [`spec.listener.port_mapping` Block](#speclistenerport_mapping-block) for details.
* `timeout` - (Optional) Timeouts for different protocols. See [`spec.listener.timeout` Block](#speclistenertimeout-block) for details.
* `tls` - (Optional) TLS properties for the listener. See [`spec.listener.tls` Block](#speclistenertls-block) for details.

### `spec.listener.connection_pool` Block

* `grpc` - (Optional) Connection pool information for gRPC listeners. See [`spec.listener.connection_pool.grpc` Block](#speclistenerconnection_poolgrpc-block) for details.
* `http` - (Optional) Connection pool information for HTTP listeners. See [`spec.listener.connection_pool.http` Block](#speclistenerconnection_poolhttp-block) for details.
* `http2` - (Optional) Connection pool information for HTTP2 listeners. See [`spec.listener.connection_pool.http2` Block](#speclistenerconnection_poolhttp2-block) for details.
* `tcp` - (Optional) Connection pool information for TCP listeners. See [`spec.listener.connection_pool.tcp` Block](#speclistenerconnection_pooltcp-block) for details.

### `spec.listener.connection_pool.grpc` Block

* `max_requests` - (Required) Maximum number of inflight requests Envoy can concurrently support across hosts in upstream cluster. Minimum value of `1`.

### `spec.listener.connection_pool.http` Block

* `max_connections` - (Required) Maximum number of outbound TCP connections Envoy can establish concurrently with all hosts in upstream cluster. Minimum value of `1`.
* `max_pending_requests` - (Optional) Number of overflowing requests after `max_connections` Envoy will queue to upstream cluster. Minimum value of `1`.

### `spec.listener.connection_pool.http2` Block

* `max_requests` - (Required) Maximum number of inflight requests Envoy can concurrently support across hosts in upstream cluster. Minimum value of `1`.

### `spec.listener.connection_pool.tcp` Block

* `max_connections` - (Required) Maximum number of outbound TCP connections Envoy can establish concurrently with all hosts in upstream cluster. Minimum value of `1`.

### `spec.listener.health_check` Block

* `healthy_threshold` - (Required) Number of consecutive successful health checks that must occur before declaring listener healthy.
* `interval_millis` - (Required) Time period in milliseconds between each health check execution.
* `path` - (Optional) Destination path for the health check request. This is only required if the specified protocol is `http` or `http2`.
* `port` - (Optional) Destination port for the health check request. This port must match the port defined in the `port_mapping` for the listener.
* `protocol` - (Required) Protocol for the health check request. Valid values are `http`, `http2`, `tcp` and `grpc`.
* `timeout_millis` - (Required) Amount of time to wait when receiving a response from the health check, in milliseconds.
* `unhealthy_threshold` - (Required) Number of consecutive failed health checks that must occur before declaring a virtual node unhealthy.

### `spec.listener.outlier_detection` Block

* `base_ejection_duration` - (Required) Base amount of time for which a host is ejected. See [`spec.listener.outlier_detection.base_ejection_duration` Block](#speclisteneroutlier_detectionbase_ejection_duration-block) for details.
* `interval` - (Required) Time interval between ejection sweep analysis. See [`spec.listener.outlier_detection.interval` Block](#speclisteneroutlier_detectioninterval-block) for details.
* `max_ejection_percent` - (Required) Maximum percentage of hosts in load balancing pool for upstream service that can be ejected. Will eject at least one host regardless of the value. Minimum value of `0`. Maximum value of `100`.
* `max_server_errors` - (Required) Number of consecutive `5xx` errors required for ejection. Minimum value of `1`.

### `spec.listener.outlier_detection.base_ejection_duration` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.outlier_detection.interval` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.port_mapping` Block

* `port` - (Required) Port used for the port mapping.
* `protocol` - (Required) Protocol used for the port mapping. Valid values are `http`, `http2`, `tcp` and `grpc`.

### `spec.listener.timeout` Block

* `grpc` - (Optional) Timeouts for gRPC listeners. See [`spec.listener.timeout.grpc` Block](#speclistenertimeoutgrpc-block) for details.
* `http` - (Optional) Timeouts for HTTP listeners. See [`spec.listener.timeout.http` Block](#speclistenertimeouthttp-block) for details.
* `http2` - (Optional) Timeouts for HTTP2 listeners. See [`spec.listener.timeout.http2` Block](#speclistenertimeouthttp2-block) for details.
* `tcp` - (Optional) Timeouts for TCP listeners. See [`spec.listener.timeout.tcp` Block](#speclistenertimeouttcp-block) for details.

### `spec.listener.timeout.grpc` Block

* `idle` - (Optional) Idle timeout. An idle timeout bounds the amount of time that a connection may be idle. See [`spec.listener.timeout.grpc.idle` Block](#speclistenertimeoutgrpcidle-block) for details.
* `per_request` - (Optional) Per request timeout. See [`spec.listener.timeout.grpc.per_request` Block](#speclistenertimeoutgrpcper_request-block) for details.

### `spec.listener.timeout.grpc.idle` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.timeout.grpc.per_request` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.timeout.http` Block

* `idle` - (Optional) Idle timeout. An idle timeout bounds the amount of time that a connection may be idle. See [`spec.listener.timeout.http.idle` Block](#speclistenertimeouthttpidle-block) for details.
* `per_request` - (Optional) Per request timeout. See [`spec.listener.timeout.http.per_request` Block](#speclistenertimeouthttpper_request-block) for details.

### `spec.listener.timeout.http.idle` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.timeout.http.per_request` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.timeout.http2` Block

* `idle` - (Optional) Idle timeout. An idle timeout bounds the amount of time that a connection may be idle. See [`spec.listener.timeout.http2.idle` Block](#speclistenertimeouthttp2idle-block) for details.
* `per_request` - (Optional) Per request timeout. See [`spec.listener.timeout.http2.per_request` Block](#speclistenertimeouthttp2per_request-block) for details.

### `spec.listener.timeout.http2.idle` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.timeout.http2.per_request` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.timeout.tcp` Block

* `idle` - (Optional) Idle timeout. An idle timeout bounds the amount of time that a connection may be idle. See [`spec.listener.timeout.tcp.idle` Block](#speclistenertimeouttcpidle-block) for details.

### `spec.listener.timeout.tcp.idle` Block

* `unit` - (Required) Unit of time. Valid values: `ms`, `s`.
* `value` - (Required) Number of time units. Minimum value of `0`.

### `spec.listener.tls` Block

* `certificate` - (Required) Listener's TLS certificate. See [`spec.listener.tls.certificate` Block](#speclistenertlscertificate-block) for details.
* `mode` - (Required) Listener's TLS mode. Valid values: `DISABLED`, `PERMISSIVE`, `STRICT`.
* `validation` - (Optional) Listener's TLS validation context. See [`spec.listener.tls.validation` Block](#speclistenertlsvalidation-block) for details.

### `spec.listener.tls.certificate` Block

* `acm` - (Optional) AWS Certificate Manager (ACM) certificate. See [`spec.listener.tls.certificate.acm` Block](#speclistenertlscertificateacm-block) for details.
* `file` - (Optional) Local file certificate. See [`spec.listener.tls.certificate.file` Block](#speclistenertlscertificatefile-block) for details.
* `sds` - (Optional) [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate. See [`spec.listener.tls.certificate.sds` Block](#speclistenertlscertificatesds-block) for details.

### `spec.listener.tls.certificate.acm` Block

* `certificate_arn` - (Required) ARN for the certificate.

### `spec.listener.tls.certificate.file` Block

* `certificate_chain` - (Required) Certificate chain for the certificate. Must be between 1 and 255 characters in length.
* `private_key` - (Required) Private key for a certificate stored on the file system of the virtual node that the proxy is running on. Must be between 1 and 255 characters in length.

### `spec.listener.tls.certificate.sds` Block

* `secret_name` - (Required) Name of the secret secret requested from the Secret Discovery Service provider representing TLS materials like a certificate or certificate chain.

### `spec.listener.tls.validation` Block

* `subject_alternative_names` - (Optional) SANs for a TLS validation context. See [`spec.listener.tls.validation.subject_alternative_names` Block](#speclistenertlsvalidationsubject_alternative_names-block) for details.
* `trust` - (Required) TLS validation context trust. See [`spec.listener.tls.validation.trust` Block](#speclistenertlsvalidationtrust-block) for details.

### `spec.listener.tls.validation.subject_alternative_names` Block

* `match` - (Required) Criteria for determining a SAN's match. See [`spec.listener.tls.validation.subject_alternative_names.match` Block](#speclistenertlsvalidationsubject_alternative_namesmatch-block) for details.

### `spec.listener.tls.validation.subject_alternative_names.match` Block

* `exact` - (Required) Values sent must match the specified values exactly.

### `spec.listener.tls.validation.trust` Block

* `file` - (Optional) TLS validation context trust for a local file certificate. See [`spec.listener.tls.validation.trust.file` Block](#speclistenertlsvalidationtrustfile-block) for details.
* `sds` - (Optional) TLS validation context trust for a [Secret Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/security/secret#secret-discovery-service-sds) certificate. See [`spec.listener.tls.validation.trust.sds` Block](#speclistenertlsvalidationtrustsds-block) for details.

### `spec.listener.tls.validation.trust.file` Block

* `certificate_chain` - (Required) Certificate trust chain for a certificate stored on the file system of the mesh endpoint that the proxy is running on. Must be between 1 and 255 characters in length.

### `spec.listener.tls.validation.trust.sds` Block

* `secret_name` - (Required) Name of the secret for a virtual node's TLS Secret Discovery Service validation context trust.

### `spec.logging` Block

* `access_log` - (Optional) Access log configuration for a virtual node. See [`spec.logging.access_log` Block](#specloggingaccess_log-block) for details.

### `spec.logging.access_log` Block

* `file` - (Optional) File object to send virtual node access logs to. See [`spec.logging.access_log.file` Block](#specloggingaccess_logfile-block) for details.

### `spec.logging.access_log.file` Block

* `format` - (Optional) Format for the logs. See [`spec.logging.access_log.file.format` Block](#specloggingaccess_logfileformat-block) for details.
* `path` - (Required) File path to write access logs to. You can use `/dev/stdout` to send access logs to standard out. Must be between 1 and 255 characters in length.

### `spec.logging.access_log.file.format` Block

* `json` - (Optional) Logging format for JSON. See [`spec.logging.access_log.file.format.json` Block](#specloggingaccess_logfileformatjson-block) for details.
* `text` - (Optional) Logging format for text. Must be between 1 and 1000 characters in length.

### `spec.logging.access_log.file.format.json` Block

* `key` - (Required) Key for the JSON. Must be between 1 and 100 characters in length.
* `value` - (Required) Value for the JSON. Must be between 1 and 100 characters in length.

### `spec.service_discovery` Block

* `aws_cloud_map` - (Optional) Any AWS Cloud Map information for the virtual node. See [`spec.service_discovery.aws_cloud_map` Block](#specservice_discoveryaws_cloud_map-block) for details.
* `dns` - (Optional) DNS service name for the virtual node. See [`spec.service_discovery.dns` Block](#specservice_discoverydns-block) for details.

### `spec.service_discovery.aws_cloud_map` Block

* `attributes` - (Optional) String map that contains attributes with values that you can use to filter instances by any custom attribute that you specified when you registered the instance. Only instances that match all of the specified key/value pairs will be returned.
* `namespace_name` - (Required) Name of the AWS Cloud Map namespace to use. Use the [`aws_service_discovery_http_namespace`](/docs/providers/aws/r/service_discovery_http_namespace.html) resource to configure a Cloud Map namespace. Must be between 1 and 1024 characters in length.
* `service_name` - (Required) Name of the AWS Cloud Map service to use. Use the [`aws_service_discovery_service`](/docs/providers/aws/r/service_discovery_service.html) resource to configure a Cloud Map service. Must be between 1 and 1024 characters in length.

### `spec.service_discovery.dns` Block

* `hostname` - (Required) DNS host name for your virtual node.
* `ip_preference` - (Optional) Preferred IP version that this virtual node uses. Valid values: `IPv6_PREFERRED`, `IPv4_PREFERRED`, `IPv4_ONLY`, `IPv6_ONLY`.
* `response_type` - (Optional) DNS response type for the virtual node. Valid values: `LOADBALANCER`, `ENDPOINTS`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the virtual node.
* `created_date` - Creation date of the virtual node.
* `id` - ID of the virtual node.
* `last_updated_date` - Last update date of the virtual node.
* `resource_owner` - Resource owner's AWS account ID.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import App Mesh virtual nodes using `mesh_name` together with the virtual node's `name`. For example:

```terraform
import {
  to = aws_appmesh_virtual_node.serviceb1
  id = "simpleapp/serviceBv1"
}
```

Using `terraform import`, import App Mesh virtual nodes using `mesh_name` together with the virtual node's `name`. For example:

```console
% terraform import aws_appmesh_virtual_node.serviceb1 simpleapp/serviceBv1
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `appmesh:DescribeVirtualNode`
- `appmesh:ListTagsForResource`

### Write (`apply`)

- `appmesh:CreateVirtualNode`
- `appmesh:DeleteVirtualNode`
- `appmesh:DescribeVirtualNode`
- `appmesh:ListTagsForResource`
- `appmesh:TagResource`
- `appmesh:UntagResource`
- `appmesh:UpdateVirtualNode`
- `iam:PassRole`
