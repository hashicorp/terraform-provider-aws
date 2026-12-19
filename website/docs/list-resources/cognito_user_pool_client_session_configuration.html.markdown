---
subcategory: "Cognito IDP (Identity Provider)"
layout: "aws"
page_title: "AWS: aws_cognito_user_pool_client_session_configuration"
description: |-
  Lists Cognito User Pool Client Session Configuration resources.
---

# List Resource: aws_cognito_user_pool_client_session_configuration

Lists Cognito User Pool Client Session Configuration resources.

Results include every app client in a user pool on the Essentials or Plus feature plan, even when its session configuration hasn't been changed from the defaults. App clients in user pools on the Lite feature plan aren't listed, because their session configuration can't be changed.

## Example Usage

```terraform
list "aws_cognito_user_pool_client_session_configuration" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
