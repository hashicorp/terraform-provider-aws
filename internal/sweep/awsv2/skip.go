// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package awsv2

import (
	"errors"
	"net"
	"net/http"

	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
)

// Check sweeper API call error for reasons to skip sweeping
// These include missing API endpoints and unsupported API calls
func SkipSweepError(err error) bool {
	// Ignore missing API endpoints
	if dnsErr, ok := errors.AsType[*net.DNSError](err); ok {
		return dnsErr.IsNotFound
	}

	// Example (lexmodels): https response error StatusCode: 503, RequestID: , api error UnknownError: UnknownError
	if tfawserr.ErrHTTPStatusCodeEquals(err, http.StatusServiceUnavailable) {
		return true
	}

	// Example: AccessDenied: The operation ListQueryLoggingConfigs is not available for the current AWS account ...
	if tfawserr.ErrMessageContains(err, "AccessDenied", "is not available for the current AWS account") {
		return true
	}
	// GovCloud has endpoints that respond with (no message provided):
	// AccessDeniedException:
	// Since acceptance test sweepers are best effort and this response is very common,
	// we allow bypassing this error globally instead of individual test sweeper fixes.
	if tfawserr.ErrCodeEquals(err, "AccessDeniedException") {
		return true
	}
	// Example (GovCloud): AccessGrantsInstanceNotExistsError: Access Grants Instance does not exist
	if tfawserr.ErrCodeEquals(err, "AccessGrantsInstanceNotExistsError") {
		return true
	}
	// Example: BadRequestException: vpc link not supported for region us-gov-west-1
	if tfawserr.ErrMessageContains(err, "BadRequestException", "not supported") {
		return true
	}
	// Example (GovCloud): DisabledOperationException: This Operation is currently not supported for your account
	if tfawserr.ErrMessageContains(err, "DisabledOperationException", "is currently not supported") {
		return true
	}
	// Example (GovCloud): ForbiddenException: HTTP status code 403: Access forbidden. You do not have permission to perform this operation. Check your credentials and try your request again
	if tfawserr.ErrCodeEquals(err, "ForbiddenException") {
		return true
	}
	// Example (GovCloud): HttpConnectionTimeoutException: Failed to connect to ...
	if tfawserr.ErrMessageContains(err, "HttpConnectionTimeoutException", "Failed to connect to") {
		return true
	}
	// Example (amp): InternalServerErrorException: Internal server error
	if tfawserr.ErrMessageContains(err, "InternalServerErrorException", "Internal server error") {
		return true
	}
	// Example (GovCloud): InvalidAction: DescribeDBProxies is not available in this region
	if tfawserr.ErrMessageContains(err, "InvalidAction", "is not available") {
		return true
	}
	// Example: InvalidAction: InvalidAction: Operation (ListPlatformApplications) is not supported in this region
	if tfawserr.ErrMessageContains(err, "InvalidAction", "is not supported") {
		return true
	}
	// Example: InvalidAction: The action DescribeTransitGatewayAttachments is not valid for this web service
	if tfawserr.ErrMessageContains(err, "InvalidAction", "is not valid") {
		return true
	}
	// Example (lightsail): InvalidInputException: Distribution-related APIs are only available in the us-east-1 Region
	if tfawserr.ErrMessageContains(err, "InvalidInputException", "Distribution-related APIs are only available in the us-east-1 Region") {
		return true
	}
	// Example (lightsail): InvalidInputException: Domain-related APIs are only available in the us-east-1 Region
	if tfawserr.ErrMessageContains(err, "InvalidInputException", "Domain-related APIs are only available in the us-east-1 Region") {
		return true
	}
	// Example (codebuild): InvalidInputException: Unknown operation ListFleets
	if tfawserr.ErrMessageContains(err, "InvalidInputException", "Unknown operation") {
		return true
	}
	// For example from us-west-2 Route53 key signing key
	if tfawserr.ErrMessageContains(err, "InvalidKeySigningKeyStatus", "cannot be deleted because") {
		return true
	}
	// InvalidParameterValue: Access Denied to API Version: APIGlobalDatabases
	if tfawserr.ErrMessageContains(err, "InvalidParameterValue", "Access Denied to API Version") {
		return true
	}
	// Ignore more unsupported API calls
	// InvalidParameterValue: Use of cache security groups is not permitted in this API version for your account.
	if tfawserr.ErrMessageContains(err, "InvalidParameterValue", "not permitted in this API version for your account") {
		return true
	}
	// Example (GovCloud): InvalidParameterValueException: Access Denied to API Version: CORNERSTONE_V1
	if tfawserr.ErrMessageContains(err, "InvalidParameterValueException", "Access Denied to API Version") {
		return true
	}
	// Example (GovCloud): InvalidParameterException: The DATA_PROTECTION_POLICY policy type is not supported in this region
	if tfawserr.ErrMessageContains(err, "InvalidParameterException", "DATA_PROTECTION_POLICY policy type is not supported in this region") {
		return true
	}
	// Example (GovCloud): The AppStream 2.0 user pool feature is not supported in the us-gov-west-1 AWS Region
	if tfawserr.ErrMessageContains(err, "InvalidParameterValueException", "feature is not supported") {
		return true
	}
	// Example (GovCloud): The AppStream 2.0 user pool feature is not supported in the us-gov-west-1 AWS Region
	if tfawserr.ErrMessageContains(err, "com.amazon.coral.service#InvalidParameterValueException", "feature is not supported") {
		return true
	}
	// Example (GovCloud): InvalidParameterValueException: This API operation is currently unavailable
	if tfawserr.ErrMessageContains(err, "InvalidParameterValueException", "This API operation is currently unavailable") {
		return true
	}
	// Example (athena): InvalidRequestException: Not authorized to make this request.
	if tfawserr.ErrMessageContains(err, "InvalidRequestException", "Not authorized to make this request") {
		return true
	}
	// Example (GovCloud): InvalidSignatureException: Credential should be scoped to a valid region
	if tfawserr.ErrMessageContains(err, "InvalidSignatureException", "Credential should be scoped to a valid region") {
		return true
	}
	// For example from us-west-2 Route53 zone
	if tfawserr.ErrMessageContains(err, "KeySigningKeyInParentDSRecord", "Due to DNS lookup failure") {
		return true
	}
	// Example (evidently):  NoLongerSupportedException: AWS Evidently has been discontinued.
	if tfawserr.ErrCodeEquals(err, "NoLongerSupportedException") {
		return true
	}
	// Example (shield): ResourceNotFoundException: The subscription does not exist
	if tfawserr.ErrMessageContains(err, "ResourceNotFoundException", "The subscription does not exist") {
		return true
	}
	// Example (GovCloud): SignatureDoesNotMatch: Credential should be scoped to a valid region
	if tfawserr.ErrMessageContains(err, "SignatureDoesNotMatch", "Credential should be scoped to a valid region") {
		return true
	}
	// For example from us-gov-east-1 IoT domain configuration
	if tfawserr.ErrMessageContains(err, "UnauthorizedException", "API is not available in") {
		return true
	}
	// Example (GovCloud): UnknownOperationException: Operation is disabled in this region
	if tfawserr.ErrMessageContains(err, "UnknownOperationException", "Operation is disabled in this region") {
		return true
	}
	// For example from us-east-1 SageMaker
	if tfawserr.ErrMessageContains(err, "UnknownOperationException", "The requested operation is not supported in the called region") {
		return true
	}
	// For example from GovCloud CloudWatch Logs: ListLogAnomalyDetectors
	if tfawserr.ErrMessageContains(err, "UnknownOperationException", "UnknownError") {
		return true
	}
	// For example from us-west-2 ECR public repository
	if tfawserr.ErrMessageContains(err, "UnsupportedCommandException", "command is only supported in") {
		return true
	}
	//  Example (ec2): UnsupportedOperation: The functionality you requested is not available in this region
	if tfawserr.ErrMessageContains(err, "UnsupportedOperation", "The functionality you requested is not available in this region") {
		return true
	}
	//  Example (ec2): UnsupportedOperation: The functionality you requested is not supported in this region
	if tfawserr.ErrMessageContains(err, "UnsupportedOperation", "The functionality you requested is not supported in this region") {
		return true
	}
	//  Example (fsx): UnsupportedOperation: This operation is unsupported.
	if tfawserr.ErrMessageContains(err, "UnsupportedOperation", "This operation is unsupported") {
		return true
	}
	// For example from us-west-1 EMR studio
	if tfawserr.ErrMessageContains(err, "ValidationException", "Account is not whitelisted to use this feature") {
		return true
	}
	// Example (ssmcontacts): ValidationException: Invalid value provided - Account not found for the request
	if tfawserr.ErrMessageContains(err, "ValidationException", "Account not found for the request") {
		return true
	}
	// Example (networksecuritymanager): ValidationException: The account is not onboarded to Network Security Manager
	if tfawserr.ErrMessageContains(err, "ValidationException", "is not onboarded to Network Security Manager") {
		return true
	}
	// Example (redshiftserverless): ValidationException: The ServerlessToServerlessRestore operation isn't supported
	if tfawserr.ErrMessageContains(err, "ValidationException", "operation isn't supported") {
		return true
	}
	// Example (observabilityadmin): ValidationException: Telemetry evaluation is not enabled for the requester account
	if tfawserr.ErrMessageContains(err, "ValidationException", "Telemetry evaluation is not enabled") {
		return true
	}
	// Example (observabilityadmin): ValidationException: Telemetry evaluation is managed by the caller's organization
	if tfawserr.ErrMessageContains(err, "ValidationException", "Telemetry evaluation is managed by the caller's organization") {
		return true
	}
	// Example (bedrockagentcore): ValidationException: WorkloadIdentity is linked to a service and cannot be deleted by the caller
	if tfawserr.ErrMessageContains(err, "ValidationException", "WorkloadIdentity is linked to a service and cannot be deleted by the caller") {
		return true
	}
	// For example from us-west-2 SageMaker device fleet
	if tfawserr.ErrMessageContains(err, "ValidationException", "We are retiring Amazon Sagemaker Edge") {
		return true
	}

	return false
}
