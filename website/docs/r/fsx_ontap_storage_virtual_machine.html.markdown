---
subcategory: "FSx"
layout: "aws"
page_title: "AWS: aws_fsx_ontap_storage_virtual_machine"
description: |-
  Manages a FSx Storage Virtual Machine.
---

# Resource: aws_fsx_ontap_storage_virtual_machine

Manages a FSx Storage Virtual Machine.
See the [FSx ONTAP User Guide](https://docs.aws.amazon.com/fsx/latest/ONTAPGuide/managing-svms.html) for more information.

## Example Usage

### Basic Usage

```terraform
resource "aws_fsx_ontap_storage_virtual_machine" "test" {
  file_system_id = aws_fsx_ontap_file_system.test.id
  name           = "test"
}
```

### Using a Self-Managed Microsoft Active Directory

Additional information for using AWS Directory Service with ONTAP File Systems can be found in the [FSx ONTAP Guide](https://docs.aws.amazon.com/fsx/latest/ONTAPGuide/self-managed-AD.html).

```terraform
resource "aws_fsx_ontap_storage_virtual_machine" "test" {
  file_system_id = aws_fsx_ontap_file_system.test.id
  name           = "mysvm"

  active_directory_configuration {
    netbios_name = "mysvm"
    self_managed_active_directory_configuration {
      dns_ips     = ["10.0.0.111", "10.0.0.222"]
      domain_name = "corp.example.com"
      password    = "avoid-plaintext-passwords"
      username    = "Admin"
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `active_directory_configuration` - (Optional) Configuration block that Amazon FSx uses to join the FSx ONTAP Storage Virtual Machine(SVM) to your Microsoft Active Directory (AD) directory. Detailed below.
* `file_system_id` - (Required) ID of the Amazon FSx ONTAP File System that this SVM will be created on.
* `name` - (Required) Name of the SVM. You can use a maximum of 47 alphanumeric characters, plus the underscore (_) special character.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `root_volume_security_style` - (Optional) Root volume security style. Valid values are `UNIX`, `NTFS`, and `MIXED`. All volumes created under this SVM will inherit the root security style unless the security style is specified on the volume. Default value is `UNIX`.
* `svm_admin_password` - (Optional) Password to use when logging on to the SVM using a secure shell (SSH) connection to the SVM's management endpoint. Doing so enables you to manage the SVM using the NetApp ONTAP CLI or REST API. If you do not specify a password, you can still use the file system's fsxadmin user to manage the SVM.
* `tags` - (Optional) Map of tags to assign to the storage virtual machine. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `active_directory_configuration` Block

The `active_directory_configuration` configuration block supports the following arguments:

* `netbios_name` - (Optional) NetBIOS name of the Active Directory computer object that will be created for your SVM. This is often the same as the SVM name but can be different. AWS limits to 15 characters because of standard NetBIOS naming limits.
* `self_managed_active_directory_configuration` - (Optional) Configuration block that Amazon FSx uses to join the SVM to your self-managed (including on-premises) Microsoft Active Directory (AD) directory. Detailed below.

### `active_directory_configuration.self_managed_active_directory_configuration` Block

The `self_managed_active_directory_configuration` configuration block supports the following arguments:

* `dns_ips` - (Required) List of up to three IP addresses of DNS servers or domain controllers in the self-managed AD directory.
* `domain_name` - (Required) Fully qualified domain name of the self-managed AD directory. For example, `corp.example.com`.
* `file_system_administrators_group` - (Optional) Name of the domain group whose members are granted administrative privileges for the SVM. The group that you specify must already exist in your domain. Defaults to `Domain Admins`.
* `organizational_unit_distinguished_name` - (Optional) Fully qualified distinguished name of the organizational unit within your self-managed AD directory that the Windows File Server instance will join. For example, `OU=FSx,DC=yourdomain,DC=corp,DC=com`. Only accepts OU as the direct parent of the SVM. If none is provided, the SVM is created in the default location of your self-managed AD directory. To learn more, see [RFC 2253](https://tools.ietf.org/html/rfc2253).
* `password` - (Required) Password for the service account on your self-managed AD domain that Amazon FSx will use to join to your AD domain.
* `username` - (Required) User name for the service account on your self-managed AD domain that Amazon FSx will use to join to your AD domain.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the storage virtual machine.
* `endpoints` - Endpoints that are used to access data or to manage the storage virtual machine using the NetApp ONTAP CLI, REST API, or NetApp SnapMirror. See [`endpoints`](#endpoints-block) below.
* `id` - Identifier of the storage virtual machine, e.g., `svm-12345678`
* `subtype` - SVM's subtype, e.g. `DEFAULT`
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `uuid` - SVM's UUID (universally unique identifier).

### `endpoints` Block

* `iscsi` - Endpoint for accessing data on your storage virtual machine via iSCSI protocol. See [`endpoints.iscsi`](#endpointsiscsi-block) below.
* `management` - Endpoint for managing your file system using the NetApp ONTAP CLI and NetApp ONTAP API. See [`endpoints.management`](#endpointsmanagement-block) below.
* `nfs` - Endpoint for accessing data on your storage virtual machine via NFS protocol. See [`endpoints.nfs`](#endpointsnfs-block) below.
* `smb` - Endpoint for accessing data on your storage virtual machine via SMB protocol. This is only set if an active_directory_configuration has been set. See [`endpoints.smb`](#endpointssmb-block) below.

#### `endpoints.iscsi` Block

* `dns_name` - Domain Name Service (DNS) name for the storage virtual machine. You can mount your storage virtual machine using its DNS name.
* `ip_addresses` - IP addresses of the storage virtual machine endpoint.

#### `endpoints.management` Block

* `dns_name` - Domain Name Service (DNS) name for the storage virtual machine. You can mount your storage virtual machine using its DNS name.
* `ip_addresses` - IP addresses of the storage virtual machine endpoint.

#### `endpoints.nfs` Block

* `dns_name` - Domain Name Service (DNS) name for the storage virtual machine. You can mount your storage virtual machine using its DNS name.
* `ip_addresses` - IP addresses of the storage virtual machine endpoint.

#### `endpoints.smb` Block

* `dns_name` - Domain Name Service (DNS) name for the storage virtual machine. You can mount your storage virtual machine using its DNS name.
* `ip_addresses` - IP addresses of the storage virtual machine endpoint.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `delete` - (Default `30m`)
* `update` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import FSx Storage Virtual Machine using the `id`. For example:

```terraform
import {
  to = aws_fsx_ontap_storage_virtual_machine.example
  id = "svm-12345678abcdef123"
}
```

Using `terraform import`, import FSx Storage Virtual Machine using the `id`. For example:

```console
% terraform import aws_fsx_ontap_storage_virtual_machine.example svm-12345678abcdef123
```

Certain resource arguments, like `svm_admin_password` and the `self_managed_active_directory` configuration block `password`, do not have a FSx API method for reading the information after creation. If these arguments are set in the Terraform configuration on an imported resource, Terraform will always show a difference. To workaround this behavior, either omit the argument from the Terraform configuration or use [`ignore_changes`](https://www.terraform.io/docs/configuration/meta-arguments/lifecycle.html#ignore_changes) to hide the difference. For example:

```terraform
resource "aws_fsx_ontap_storage_virtual_machine" "example" {
  # ... other configuration ...

  svm_admin_password = "avoid-plaintext-passwords"

  # There is no FSx API for reading svm_admin_password
  lifecycle {
    ignore_changes = [svm_admin_password]
  }
}
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `fsx:DescribeStorageVirtualMachines`
- `fsx:ListTagsForResource`

### Write (`apply`)

- `fsx:CreateStorageVirtualMachine`
- `fsx:DeleteStorageVirtualMachine`
- `fsx:DescribeStorageVirtualMachines`
- `fsx:ListTagsForResource`
- `fsx:TagResource`
- `fsx:UntagResource`
- `fsx:UpdateStorageVirtualMachine`
