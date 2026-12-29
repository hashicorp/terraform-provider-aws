// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package rds

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func validEventSubscriptionName(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[A-Za-z][0-9A-Za-z-]*$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only ASCII letters, digits, and hyphens allowed in %q, and it must begin with a letter", k))
	}
	// When using name prefix, the generated suffix will always end with a number, so this check is not relevant
	if strings.HasSuffix(value, "-") {
		errors = append(errors, fmt.Errorf(
			"%q cannot end with a hyphen", k))
	}
	if strings.Contains(value, "--") {
		errors = append(errors, fmt.Errorf(
			"%q cannot contain two consecutive hyphens", k))
	}
	if len(value) > 255 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than 255 characters", k))
	}
	return
}

func validEventSubscriptionNamePrefix(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[A-Za-z][0-9A-Za-z-]*$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only ASCII letters, digits, and hyphens allowed in %q, and it must begin with a letter", k))
	}
	if strings.Contains(value, "--") {
		errors = append(errors, fmt.Errorf(
			"%q cannot contain two consecutive hyphens", k))
	}
	// When using name prefix, the limit must account for the generated suffix that is 26 characters long
	if len(value) > 229 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than 229 characters", k))
	}
	return
}

func validOptionGroupName(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[a-z]`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"first character of %q must be a letter", k))
	}
	if !regexache.MustCompile(`^[0-9a-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only lowercase alphanumeric characters and hyphens allowed in %q", k))
	}
	if regexache.MustCompile(`--`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot contain two consecutive hyphens", k))
	}
	if regexache.MustCompile(`-$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot end with a hyphen", k))
	}
	if len(value) > 255 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be greater than 255 characters", k))
	}
	return
}

func validOptionGroupNamePrefix(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[a-z]`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"first character of %q must be a letter", k))
	}
	if !regexache.MustCompile(`^[0-9a-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only alphanumeric characters and hyphens allowed in %q", k))
	}
	if regexache.MustCompile(`--`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot contain two consecutive hyphens", k))
	}
	if len(value) > 229 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be greater than 229 characters", k))
	}
	return
}

func validParamGroupName(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[0-9a-z.-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only lowercase alphanumeric characters, periods, and hyphens allowed in parameter group %q", k))
	}
	if !regexache.MustCompile(`^[a-z]`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"first character of parameter group %q must be a letter", k))
	}
	if regexache.MustCompile(`--`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"parameter group %q cannot contain two consecutive hyphens", k))
	}
	if regexache.MustCompile(`-$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"parameter group %q cannot end with a hyphen", k))
	}
	if len(value) > 255 {
		errors = append(errors, fmt.Errorf(
			"parameter group %q cannot be greater than 255 characters", k))
	}
	return
}

func validParamGroupNamePrefix(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[0-9a-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only lowercase alphanumeric characters and hyphens allowed in parameter group %q", k))
	}
	if !regexache.MustCompile(`^[a-z]`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"first character of parameter group %q must be a letter", k))
	}
	if regexache.MustCompile(`--`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"parameter group %q cannot contain two consecutive hyphens", k))
	}
	if len(value) > 229 {
		errors = append(errors, fmt.Errorf(
			"parameter group %q cannot be greater than 229 characters", k))
	}
	return
}

func validSubnetGroupName(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[0-9a-z_ .-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only lowercase alphanumeric characters, hyphens, underscores, periods, and spaces allowed in %q", k))
	}
	if len(value) > 255 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than 255 characters", k))
	}
	if regexache.MustCompile(`(?i)^default$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q is not allowed as %q", "Default", k))
	}
	return
}

func validSubnetGroupNamePrefix(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[0-9a-z_ .-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only lowercase alphanumeric characters, hyphens, underscores, periods, and spaces allowed in %q", k))
	}
	if len(value) > 229 {
		errors = append(errors, fmt.Errorf(
			"%q cannot be longer than 229 characters", k))
	}
	return
}

func validIdentifier(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[0-9a-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only lowercase alphanumeric characters and hyphens allowed in %q", k))
	}
	if !regexache.MustCompile(`^[a-z]`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"first character of %q must be a letter", k))
	}
	if regexache.MustCompile(`--`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot contain two consecutive hyphens", k))
	}
	if regexache.MustCompile(`-$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot end with a hyphen", k))
	}
	return
}

func validIdentifierPrefix(v any, k string) (ws []string, errors []error) {
	value := v.(string)
	if !regexache.MustCompile(`^[0-9a-z-]+$`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"only lowercase alphanumeric characters and hyphens allowed in %q", k))
	}
	if !regexache.MustCompile(`^[a-z]`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"first character of %q must be a letter", k))
	}
	if regexache.MustCompile(`--`).MatchString(value) {
		errors = append(errors, fmt.Errorf(
			"%q cannot contain two consecutive hyphens", k))
	}
	return
}

// customizeDiffValidateWindows returns an error if the daily backup window overlaps the weekly maintenance window.
func customizeDiffValidateWindows(backupAttr, maintenanceAttr string) schema.CustomizeDiffFunc {
	return func(_ context.Context, d *schema.ResourceDiff, _ any) error {
		if d.Id() != "" && !d.HasChanges(backupAttr, maintenanceAttr) {
			return nil
		}

		// Unknown values, including a window that RDS chooses at creation, are read as "".
		backup, maintenance := d.Get(backupAttr).(string), d.Get(maintenanceAttr).(string)
		if backup == "" || maintenance == "" {
			return nil
		}

		overlap, err := windowsOverlap(backup, maintenance)
		if err != nil {
			return err
		}
		if overlap {
			return fmt.Errorf("%q (%s) and %q (%s) must not overlap", backupAttr, backup, maintenanceAttr, maintenance)
		}

		return nil
	}
}

// windowsOverlap reports whether a daily window (hh24:mi-hh24:mi) and a weekly window (ddd:hh24:mi-ddd:hh24:mi)
// have any time in common. Windows that only touch don't overlap.
func windowsOverlap(daily, weekly string) (bool, error) {
	const (
		minutesPerDay  = 24 * 60
		minutesPerWeek = 7 * minutesPerDay
	)
	var startHour, startMinute, endHour, endMinute int

	if _, err := fmt.Sscanf(daily, "%d:%d-%d:%d", &startHour, &startMinute, &endHour, &endMinute); err != nil {
		return false, fmt.Errorf("parsing window (%s): %w", daily, err)
	}
	dailyStart, dailyEnd := startHour*60+startMinute, endHour*60+endMinute
	if dailyEnd < dailyStart {
		dailyEnd += minutesPerDay
	}

	var startDay, endDay string
	if _, err := fmt.Sscanf(strings.ToLower(weekly), "%3s:%d:%d-%3s:%d:%d", &startDay, &startHour, &startMinute, &endDay, &endHour, &endMinute); err != nil {
		return false, fmt.Errorf("parsing window (%s): %w", weekly, err)
	}
	days := []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	weeklyStart := slices.Index(days, startDay)*minutesPerDay + startHour*60 + startMinute
	weeklyEnd := slices.Index(days, endDay)*minutesPerDay + endHour*60 + endMinute
	if weeklyEnd < weeklyStart {
		weeklyEnd += minutesPerWeek
	}

	// Start from the previous day, whose daily window can run past midnight.
	for offset := -minutesPerDay; offset < weeklyEnd; offset += minutesPerDay {
		if dailyStart+offset < weeklyEnd && weeklyStart < dailyEnd+offset {
			return true, nil
		}
	}

	return false, nil
}
