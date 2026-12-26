// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package s3

import (
	"fmt"
)

// Error code constants missing from AWS Go SDK:
// https://docs.aws.amazon.com/sdk-for-go/api/service/s3/#pkg-constants

const (
	errCodeAccessDenied                         = "AccessDenied"
	errCodeBucketAlreadyExists                  = "BucketAlreadyExists"
	errCodeBucketAlreadyOwnedByYou              = "BucketAlreadyOwnedByYou"
	errCodeBucketNotEmpty                       = "BucketNotEmpty"
	errCodeIllegalLocationConstraintException   = "IllegalLocationConstraintException"
	errCodeInvalidArgument                      = "InvalidArgument"
	errCodeInvalidBucketState                   = "InvalidBucketState"
	errCodeInvalidLocationConstraint            = "InvalidLocationConstraint"
	errCodeInvalidRequest                       = "InvalidRequest"
	errCodeMalformedPolicy                      = "MalformedPolicy"
	errCodeMalformedXML                         = "MalformedXML"
	errCodeMetadataConfigurationNotFound        = "MetadataConfigurationNotFound"
	errCodeMethodNotAllowed                     = "MethodNotAllowed"
	errCodeNoSuchBucket                         = "NoSuchBucket"
	errCodeNoSuchBucketPolicy                   = "NoSuchBucketPolicy"
	errCodeNoSuchConfiguration                  = "NoSuchConfiguration"
	errCodeNoSuchCORSConfiguration              = "NoSuchCORSConfiguration"
	errCodeNoSuchLifecycleConfiguration         = "NoSuchLifecycleConfiguration"
	errCodeNoSuchKey                            = "NoSuchKey"
	errCodeNoSuchPublicAccessBlockConfiguration = "NoSuchPublicAccessBlockConfiguration"
	errCodeNoSuchTagSet                         = "NoSuchTagSet"
	errCodeNoSuchTagSetError                    = "NoSuchTagSetError"
	errCodeNoSuchWebsiteConfiguration           = "NoSuchWebsiteConfiguration"
	errCodeNotImplemented                       = "NotImplemented"
	// errCodeObjectLockConfigurationNotFound should be used with tfawserr.ErrCodeContains, not tfawserr.ErrCodeEquals.
	// Reference: https://github.com/hashicorp/terraform-provider-aws/pull/26317.
	errCodeObjectLockConfigurationNotFound           = "ObjectLockConfigurationNotFound"
	errCodeObjectLockConfigurationNotFoundError      = "ObjectLockConfigurationNotFoundError"
	errCodeOperationAborted                          = "OperationAborted"
	errCodeOwnershipControlsNotFoundError            = "OwnershipControlsNotFoundError"
	errCodeReplicationConfigurationNotFound          = "ReplicationConfigurationNotFoundError"
	errCodeServerSideEncryptionConfigurationNotFound = "ServerSideEncryptionConfigurationNotFoundError"
	errCodeUnsupportedArgument                       = "UnsupportedArgument"
	// errCodeXNotImplemented, errCodeUnsupportedOperation are returned from third-party S3 API implementations.
	// References:
	//   https://github.com/hashicorp/terraform-provider-aws/issues/14645.
	//   https://github.com/hashicorp/terraform-provider-aws/pull/37801.
	errCodeXNotImplemented      = "XNotImplemented"
	errCodeUnsupportedOperation = "UnsupportedOperation"
)

func errDirectoryBucket(err error) error {
	return fmt.Errorf("directory buckets are not supported: %w", err)
}
