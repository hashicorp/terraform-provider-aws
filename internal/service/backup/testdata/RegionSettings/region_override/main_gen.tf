# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_backup_region_settings" "test" {
  region = var.region

  resource_type_opt_in_preference = {
    "Aurora"                           = true
    "BackupExternal-MSSQL_DATABASE"    = true
    "BackupExternal-NAS_FILESYSTEM"    = true
    "BackupExternal-ORACLEDB_DATABASE" = true
    "BackupExternal-SERVER_FILESYSTEM" = true
    "BackupExternal-VMWARE_VM"         = true
    "CloudFormation"                   = true
    "DocumentDB"                       = true
    "DSQL"                             = true
    "DynamoDB"                         = true
    "EBS"                              = true
    "EC2"                              = true
    "EFS"                              = true
    "EKS"                              = true
    "FSx"                              = true
    "Neptune"                          = true
    "RDS"                              = true
    "Redshift"                         = true
    "Redshift Serverless"              = true
    "S3"                               = true
    "SAP HANA on Amazon EC2"           = true
    "Storage Gateway"                  = true
    "Timestream"                       = true
    "VirtualMachine"                   = true
  }
}


variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}
