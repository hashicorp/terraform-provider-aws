---
subcategory: "ELB Classic"
layout: "aws"
page_title: "AWS: aws_lb_cookie_stickiness_policy"
description: |-
  Provides a load balancer cookie stickiness policy, which allows an ELB to control the sticky session lifetime of the browser.
---

# Resource: aws_lb_cookie_stickiness_policy

Provides a load balancer cookie stickiness policy, which allows an ELB to control the sticky session lifetime of the browser.

## Example Usage

```terraform
resource "aws_elb" "lb" {
  name               = "test-lb"
  availability_zones = ["us-east-1a"]

  listener {
    instance_port     = 8000
    instance_protocol = "http"
    lb_port           = 80
    lb_protocol       = "http"
  }
}

resource "aws_lb_cookie_stickiness_policy" "foo" {
  name                     = "foo-policy"
  load_balancer            = aws_elb.lb.id
  lb_port                  = 80
  cookie_expiration_period = 600
}
```

## Argument Reference

This resource supports the following arguments:

* `cookie_expiration_period` - (Optional) Time period after which the session cookie should be considered stale, expressed in seconds.
* `lb_port` - (Required) Load balancer port to which the policy should be applied. This must be an active listener on the load balancer.
* `load_balancer` - (Required) Load balancer to which the policy should be attached.
* `name` - (Required) Name of the stickiness policy.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ID of the policy.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `elasticloadbalancing:DescribeLoadBalancerPolicies`
- `elasticloadbalancing:DescribeLoadBalancers`

### Write (`apply`)

- `elasticloadbalancing:CreateLBCookieStickinessPolicy`
- `elasticloadbalancing:DeleteLoadBalancerPolicy`
- `elasticloadbalancing:DescribeLoadBalancerPolicies`
- `elasticloadbalancing:DescribeLoadBalancers`
- `elasticloadbalancing:SetLoadBalancerPoliciesOfListener`
