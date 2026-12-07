## metalcloud-cli infrastructure add-user

Add a user to an infrastructure with access permissions

### Synopsis

Grant a user access to a specific infrastructure by their email address.

This command adds the specified user to the infrastructure's access control list,
allowing them to view and potentially modify the infrastructure based on their
permissions level.

Arguments:
  infrastructure_id_or_label  The ID (numeric) or label (string) of the infrastructure
  user_email                  Email address of the user to add
  create_if_not_exists       Optional: "true" to create user if they don't exist (default: "false")

Examples:
  # Add existing user to infrastructure
  metalcloud-cli infrastructure add-user 123 "user@example.com"

  # Add user by infrastructure label
  metalcloud-cli infrastructure add-user "web-cluster" "admin@company.com"

  # Add user and create if they don't exist
  metalcloud-cli infrastructure add-user my-infra "newuser@company.com" true

```
metalcloud-cli infrastructure add-user infrastructure_id_or_label user_email [create_if_not_exists] [flags]
```

### Options

```
  -h, --help[=true|false]   help for add-user
```

### Options inherited from parent commands

```
  -k, --api_key string                      MetalCloud API token (msat_...), or a legacy API key (<user id>:<key>), which works only until it expires
  -c, --config string                       Config file path
  -d, --debug[=true|false]                  Set to enable debug logging
  -e, --endpoint string                     MetalCloud API endpoint
  -f, --format string                       Output format. Supported values are 'text','csv','md','json','yaml'. (default "text")
  -i, --insecure_skip_verify[=true|false]   Set to allow insecure transport
  -l, --log_file string                     Log file path
      --service-account-token-file string   Sign in as a service account with the provider token in this file (or set METALCLOUD_SERVICE_ACCOUNT_TOKEN_FILE).
  -v, --verbosity string                    Log level verbosity (default "INFO")
```

### SEE ALSO

* [metalcloud-cli infrastructure](metalcloud-cli_infrastructure.md)	 - Manage infrastructure resources and configurations

