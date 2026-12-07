## metalcloud-cli account users

List all users associated with a specific account

### Synopsis

List all users associated with a specific account in the MetalCloud platform.

This command displays a list of users that belong to the specified account, 
including their user details, roles, and permissions within that account. 
The account is identified by its unique account ID.

Required Permissions:
  - users:read

Arguments:
  account_id    The unique identifier of the account to list users for

Examples:
  # List users for a specific account
  metalcloud-cli account users 1234

  # List users in JSON format
  metalcloud-cli account users 1234 -o json

  # Using aliases
  metalcloud-cli account get-users 1234
  metalcloud-cli account list-users 1234

```
metalcloud-cli account users account_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for users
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

* [metalcloud-cli account](metalcloud-cli_account.md)	 - Manage user accounts and account-related operations

