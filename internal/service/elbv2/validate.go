// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbv2

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	sdkid "github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
)

func validName(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if len(value) == 0 {
		return // short-circuit
	}
	if len(value) > 32 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than 32 characters: %q", k, value))
	}
	if !regexache.MustCompile(`^[0-9A-Za-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only alphanumeric characters and hyphens allowed in %q: %q",
			k, value))
	}
	if regexache.MustCompile(`^-`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot begin with a hyphen: %q", k, value))
	}
	if regexache.MustCompile(`-$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot end with a hyphen: %q", k, value))
	}
	if regexache.MustCompile(`^internal-`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			`%q cannot begin with "internal-": %q`, k, value))
	}
	return
}

func validNamePrefix(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[0-9A-Za-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only alphanumeric characters and hyphens allowed in %q: %q",
			k, value))
	}
	if len(value) > 6 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than 6 characters: %q", k, value))
	}
	if regexache.MustCompile(`^-`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot begin with a hyphen: %q", k, value))
	}
	if regexache.MustCompile(`^internal-`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			`%q cannot begin with "internal-": %q`, k, value))
	}
	return
}

func validTargetGroupName(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if len(value) > 32 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than 32 characters", k))
	}
	if !regexache.MustCompile(`^[0-9A-Za-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only alphanumeric characters and hyphens allowed in %q", k))
	}
	if regexache.MustCompile(`^-`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot begin with a hyphen", k))
	}
	if regexache.MustCompile(`-$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot end with a hyphen", k))
	}
	return
}

func validTargetGroupNamePrefix(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	prefixMaxLength := 32 - sdkid.UniqueIDSuffixLength
	if len(value) > prefixMaxLength {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than %d characters", k, prefixMaxLength))
	}
	if !regexache.MustCompile(`^[0-9A-Za-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only alphanumeric characters and hyphens allowed in %q", k))
	}
	if regexache.MustCompile(`^-`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot begin with a hyphen", k))
	}
	return
}

func validTargetGroupHealthInput(v any, k string) (ws []string, errors []error) {
	value := v.(string)

	if value != "off" {
		_, err := strconv.Atoi(value)
		if err != nil {
			errors = append(errors, fmt.Errorf(
				"%q must be an integer or 'off'", k))
		}
	}
	return
}

func validTargetGroupHealthPercentageInput(v any, k string) (ws []string, errors []error) {
	value := v.(string)

	if value != "off" {
		intValue, err := strconv.Atoi(value)
		if err != nil || intValue < 1 || intValue > 100 {
			errors = append(errors, fmt.Errorf(
				"%q must be an integer between 0 and 100 or 'off'", k))
		}
	}
	return
}

// validateSANURIFilterValue applies the API's rules for a san-uri client certificate identity filter value:
// it begins with a letter, the part before the first colon (the whole value when there is none) holds only
// letters, digits, '+', '-' or '.', and an exact match contains a colon.
func validateSANURIFilterValue(matchType, value string) error {
	scheme, _, hasColon := strings.Cut(value, ":")
	if !regexache.MustCompile(`^[A-Za-z]`).MatchString(value) {
		return fmt.Errorf("san-uri value %q must begin with a letter", value)
	}
	if !regexache.MustCompile(`^[0-9A-Za-z+.-]+$`).MatchString(scheme) {
		return fmt.Errorf("san-uri value %q can only contain letters, digits, '+', '-', or '.' before the first colon", value)
	}
	if matchType == string(awstypes.ClientCertificateIdentityFilterMatchTypeExact) && !hasColon {
		return fmt.Errorf("san-uri value %q must contain a colon when match_type is %q", value, matchType)
	}
	return nil
}
