// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package wafv2

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/wafv2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
)

const testShieldMitigationRuleName = "ShieldMitigationRuleGroup_123456789012_d2b7c2a5-6f3e-4b8e-9c1d-0a1b2c3d4e5f_example"

func testShieldRuleGroupReferenceRule(name string, priority int32) awstypes.Rule {
	return awstypes.Rule{
		Name:     aws.String(name),
		Priority: priority,
		Statement: &awstypes.Statement{
			RuleGroupReferenceStatement: &awstypes.RuleGroupReferenceStatement{
				ARN: aws.String("rule-group-arn"),
			},
		},
	}
}

func testShieldManagedRuleGroupRule(name string, priority int32, vendorName, ruleGroupName string) awstypes.Rule {
	return awstypes.Rule{
		Name:     aws.String(name),
		Priority: priority,
		Statement: &awstypes.Statement{
			ManagedRuleGroupStatement: &awstypes.ManagedRuleGroupStatement{
				Name:       aws.String(ruleGroupName),
				VendorName: aws.String(vendorName),
			},
		},
	}
}

func testRuleNames(rules []awstypes.Rule) []string {
	var names []string
	for _, r := range rules {
		names = append(names, aws.ToString(r.Name))
	}
	return names
}

func TestFindShieldRule(t *testing.T) {
	t.Parallel()

	customer := testShieldRuleGroupReferenceRule("rule-1", 1)
	mitigation := testShieldRuleGroupReferenceRule(testShieldMitigationRuleName, 10000000)
	antiDDoS := func(priority int32) awstypes.Rule {
		return testShieldManagedRuleGroupRule(shieldAntiDDoSRuleName, priority, "AWS", shieldAntiDDoSRuleName)
	}

	testCases := map[string]struct {
		rules []awstypes.Rule
		want  []string
	}{
		"no Shield rules": {
			rules: []awstypes.Rule{customer},
		},
		"ShieldMitigationRuleGroup only": {
			rules: []awstypes.Rule{customer, mitigation},
			want:  []string{testShieldMitigationRuleName},
		},
		"AntiDDoS rule before the mitigation rule": {
			rules: []awstypes.Rule{customer, antiDDoS(9999999), mitigation},
			want:  []string{shieldAntiDDoSRuleName, testShieldMitigationRuleName},
		},
		"AntiDDoS rule after the mitigation rule": {
			rules: []awstypes.Rule{customer, mitigation, antiDDoS(10000001)},
			want:  []string{testShieldMitigationRuleName, shieldAntiDDoSRuleName},
		},
		"AntiDDoS rule at any other priority": {
			rules: []awstypes.Rule{mitigation, antiDDoS(156)},
			want:  []string{testShieldMitigationRuleName, shieldAntiDDoSRuleName},
		},
		"AntiDDoS rule without the mitigation rule": {
			rules: []awstypes.Rule{customer, antiDDoS(9999999)},
		},
		"AntiDDoS rule with another name": {
			rules: []awstypes.Rule{mitigation, testShieldManagedRuleGroupRule("anti-ddos", 9999999, "AWS", shieldAntiDDoSRuleName)},
			want:  []string{testShieldMitigationRuleName},
		},
		"other managed rule group with the AntiDDoS rule name": {
			rules: []awstypes.Rule{mitigation, testShieldManagedRuleGroupRule(shieldAntiDDoSRuleName, 9999999, "AWS", "AWSManagedRulesCommonRuleSet")},
			want:  []string{testShieldMitigationRuleName},
		},
		"other vendor": {
			rules: []awstypes.Rule{mitigation, testShieldManagedRuleGroupRule(shieldAntiDDoSRuleName, 9999999, "Example", shieldAntiDDoSRuleName)},
			want:  []string{testShieldMitigationRuleName},
		},
		"AntiDDoS rule name without a statement": {
			rules: []awstypes.Rule{mitigation, {Name: aws.String(shieldAntiDDoSRuleName), Priority: 9999999}},
			want:  []string{testShieldMitigationRuleName},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := testRuleNames(findShieldRule(testCase.rules)); !slices.Equal(got, testCase.want) {
				t.Errorf("findShieldRule() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFilterWebACLRules(t *testing.T) {
	t.Parallel()

	customer := testShieldRuleGroupReferenceRule("rule-1", 1)
	mitigation := testShieldRuleGroupReferenceRule(testShieldMitigationRuleName, 10000000)
	antiDDoS := testShieldManagedRuleGroupRule(shieldAntiDDoSRuleName, 9999999, "AWS", shieldAntiDDoSRuleName)

	testCases := map[string]struct {
		rules       []awstypes.Rule
		configRules []awstypes.Rule
		want        []string
	}{
		"no Shield rules": {
			rules:       []awstypes.Rule{customer},
			configRules: []awstypes.Rule{customer},
			want:        []string{"rule-1"},
		},
		"both Shield rules removed": {
			rules:       []awstypes.Rule{customer, antiDDoS, mitigation},
			configRules: []awstypes.Rule{customer},
			want:        []string{"rule-1"},
		},
		"AntiDDoS rule without the mitigation rule is kept": {
			rules:       []awstypes.Rule{customer, antiDDoS},
			configRules: []awstypes.Rule{customer},
			want:        []string{"rule-1", shieldAntiDDoSRuleName},
		},
		"AntiDDoS rule declared in the configuration is kept": {
			rules:       []awstypes.Rule{customer, antiDDoS, mitigation},
			configRules: []awstypes.Rule{customer, antiDDoS},
			want:        []string{"rule-1", shieldAntiDDoSRuleName},
		},
		"AntiDDoS rule at another priority is removed": {
			rules:       []awstypes.Rule{customer, mitigation, testShieldManagedRuleGroupRule(shieldAntiDDoSRuleName, 10000001, "AWS", shieldAntiDDoSRuleName)},
			configRules: []awstypes.Rule{customer},
			want:        []string{"rule-1"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := testRuleNames(filterWebACLRules(testCase.rules, testCase.configRules)); !slices.Equal(got, testCase.want) {
				t.Errorf("filterWebACLRules() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAppendShieldRules(t *testing.T) {
	t.Parallel()

	customer := testShieldRuleGroupReferenceRule("rule-1", 1)
	mitigation := testShieldRuleGroupReferenceRule(testShieldMitigationRuleName, 10000000)
	antiDDoS := testShieldManagedRuleGroupRule(shieldAntiDDoSRuleName, 9999999, "AWS", shieldAntiDDoSRuleName)

	testCases := map[string]struct {
		rules       []awstypes.Rule
		remoteRules []awstypes.Rule
		want        []string
	}{
		"no Shield rules": {
			rules:       []awstypes.Rule{customer},
			remoteRules: []awstypes.Rule{customer},
			want:        []string{"rule-1"},
		},
		"both Shield rules added": {
			rules:       []awstypes.Rule{customer},
			remoteRules: []awstypes.Rule{customer, mitigation, antiDDoS},
			want:        []string{"rule-1", testShieldMitigationRuleName, shieldAntiDDoSRuleName},
		},
		"Shield rule declared in the configuration is not added twice": {
			rules:       []awstypes.Rule{customer, mitigation},
			remoteRules: []awstypes.Rule{customer, mitigation, antiDDoS},
			want:        []string{"rule-1", testShieldMitigationRuleName, shieldAntiDDoSRuleName},
		},
		"customer rules removed from the configuration are not added": {
			rules:       nil,
			remoteRules: []awstypes.Rule{customer, mitigation, antiDDoS},
			want:        []string{testShieldMitigationRuleName, shieldAntiDDoSRuleName},
		},
		"AntiDDoS rule without the mitigation rule is not added": {
			rules:       []awstypes.Rule{customer},
			remoteRules: []awstypes.Rule{customer, antiDDoS},
			want:        []string{"rule-1"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := testRuleNames(appendShieldRules(testCase.rules, testCase.remoteRules)); !slices.Equal(got, testCase.want) {
				t.Errorf("appendShieldRules() = %v, want %v", got, testCase.want)
			}
		})
	}
}

// testShieldRulesJSON is the pair of rules that Shield Advanced automatic application layer DDoS mitigation added
// to a web ACL, as returned by GetWebACL (account IDs and rule group IDs replaced).
// See https://github.com/hashicorp/terraform-provider-aws/pull/50830#issuecomment-7702904911.
const testShieldRulesJSON = `[
  {
    "Name": %[1]q,
    "Priority": 10000000,
    "Statement": {
      "RuleGroupReferenceStatement": {
        "ARN": %[2]q
      }
    },
    "VisibilityConfig": {
      "SampledRequestsEnabled": false,
      "CloudWatchMetricsEnabled": true,
      "MetricName": %[1]q
    },
    "OverrideAction": {
      "None": {}
    }
  },
  {
    "Name": "AWSManagedRulesAntiDDoSRuleSet",
    "Priority": 10000001,
    "Statement": {
      "ManagedRuleGroupStatement": {
        "VendorName": "AWS",
        "Name": "AWSManagedRulesAntiDDoSRuleSet",
        "ManagedRuleGroupConfigs": [
          {
            "AWSManagedRulesAntiDDoSRuleSet": {
              "ClientSideActionConfig": {
                "Challenge": {
                  "UsageOfAction": "DISABLED",
                  "Sensitivity": "HIGH",
                  "ExemptUriRegularExpressions": [
                    {
                      "RegexString": "\\/api\\/|\\.(acc|avi|css|gif|ico|jpe?g|js|json|mp[34]|ogg|otf|pdf|png|tiff?|ttf|webm|webp|woff2?|xml)$"
                    }
                  ]
                }
              },
              "SensitivityToBlock": "LOW"
            }
          }
        ],
        "RuleActionOverrides": [
          {
            "Name": "DDoSRequests",
            "ActionToUse": {
              "Count": {}
            }
          }
        ]
      }
    },
    "VisibilityConfig": {
      "SampledRequestsEnabled": false,
      "CloudWatchMetricsEnabled": true,
      "MetricName": "AWSManagedRulesAntiDDoSRuleSet"
    },
    "OverrideAction": {
      "None": {}
    }
  }
]`

// TestShieldRulesFromGetWebACL checks the Shield rules as a user's web ACL returned them: both are recognized,
// neither shows up in the web ACL's rules, and an update sends both back unchanged.
func TestShieldRulesFromGetWebACL(t *testing.T) {
	t.Parallel()

	const mitigationRuleName = "ShieldMitigationRuleGroup_111111111111_2219417c-ab12-4d4c-ab12-5ead55083436_4279684c-ab12-4830-9133-5cfe87dfa61f"
	ruleGroupARN := fmt.Sprintf("arn:%s:wafv2:%s:222222222222:global/rulegroup/%s/cc90828f-b2ae-4fd4-b7dd-dd306a94237e", endpoints.AwsPartitionID, endpoints.UsEast1RegionID, mitigationRuleName)

	shieldRules, err := expandWebACLRulesJSON(fmt.Sprintf(testShieldRulesJSON, mitigationRuleName, ruleGroupARN))
	if err != nil {
		t.Fatalf("decoding rules: %s", err)
	}

	customer := testShieldRuleGroupReferenceRule("rule-1", 1)
	remoteRules := append([]awstypes.Rule{customer}, shieldRules...)

	if got, want := testRuleNames(findShieldRule(remoteRules)), []string{mitigationRuleName, shieldAntiDDoSRuleName}; !slices.Equal(got, want) {
		t.Errorf("findShieldRule() = %v, want %v", got, want)
	}

	if got, want := testRuleNames(filterWebACLRules(remoteRules, []awstypes.Rule{customer})), []string{"rule-1"}; !slices.Equal(got, want) {
		t.Errorf("filterWebACLRules() = %v, want %v", got, want)
	}

	got := appendShieldRules([]awstypes.Rule{customer}, remoteRules)
	if !reflect.DeepEqual(got, remoteRules) {
		t.Fatalf("appendShieldRules() = %v, want the rules from GetWebACL unchanged: %v", testRuleNames(got), testRuleNames(remoteRules))
	}

	// The Anti-DDoS configuration that Shield set is decoded, and the rule sent back on update keeps it.
	testCheckShieldAntiDDoSRuleConfig(t, "decoded", shieldRules[1])
	testCheckShieldAntiDDoSRuleConfig(t, "sent on update", got[2])
}

// testShieldAntiDDoSExemptURIRegex is the exempt URI regular expression in testShieldRulesJSON, once decoded.
const testShieldAntiDDoSExemptURIRegex = `\/api\/|\.(acc|avi|css|gif|ico|jpe?g|js|json|mp[34]|ogg|otf|pdf|png|tiff?|ttf|webm|webp|woff2?|xml)$`

// testCheckShieldAntiDDoSRuleConfig checks each AWSManagedRulesAntiDDoSRuleSet setting of testShieldRulesJSON on rule.
func testCheckShieldAntiDDoSRuleConfig(t *testing.T, which string, rule awstypes.Rule) {
	t.Helper()

	if aws.ToString(rule.Name) != shieldAntiDDoSRuleName {
		t.Fatalf("%s rule name = %q, want %q", which, aws.ToString(rule.Name), shieldAntiDDoSRuleName)
	}
	if rule.Statement == nil || rule.Statement.ManagedRuleGroupStatement == nil || len(rule.Statement.ManagedRuleGroupStatement.ManagedRuleGroupConfigs) != 1 {
		t.Fatalf("%s rule: want a managed rule group statement with one managed rule group config", which)
	}
	config := rule.Statement.ManagedRuleGroupStatement.ManagedRuleGroupConfigs[0].AWSManagedRulesAntiDDoSRuleSet
	if config == nil {
		t.Fatalf("%s rule: AWSManagedRulesAntiDDoSRuleSet is nil", which)
	}

	if got, want := config.SensitivityToBlock, awstypes.SensitivityToActLow; got != want {
		t.Errorf("%s rule SensitivityToBlock = %q, want %q", which, got, want)
	}

	if config.ClientSideActionConfig == nil || config.ClientSideActionConfig.Challenge == nil {
		t.Fatalf("%s rule: ClientSideActionConfig.Challenge is nil", which)
	}
	challenge := config.ClientSideActionConfig.Challenge
	if got, want := challenge.UsageOfAction, awstypes.UsageOfActionDisabled; got != want {
		t.Errorf("%s rule Challenge.UsageOfAction = %q, want %q", which, got, want)
	}
	if got, want := challenge.Sensitivity, awstypes.SensitivityToActHigh; got != want {
		t.Errorf("%s rule Challenge.Sensitivity = %q, want %q", which, got, want)
	}
	if got, want := len(challenge.ExemptUriRegularExpressions), 1; got != want {
		t.Fatalf("%s rule Challenge.ExemptUriRegularExpressions has %d elements, want %d", which, got, want)
	}
	if got, want := aws.ToString(challenge.ExemptUriRegularExpressions[0].RegexString), testShieldAntiDDoSExemptURIRegex; got != want {
		t.Errorf("%s rule Challenge.ExemptUriRegularExpressions[0].RegexString = %q, want %q", which, got, want)
	}
}
