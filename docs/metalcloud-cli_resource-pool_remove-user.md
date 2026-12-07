## metalcloud-cli resource-pool remove-user

Revoke user access from a resource pool

### Synopsis

Revoke a user's access from a resource pool by specifying the resource pool ID and user ID.

This command removes a user from a resource pool, revoking their access to the resources
within that pool. The user will no longer be able to interact with resources in this pool.

Arguments:
  pool_id    The numeric ID of the resource pool
  user_id    The numeric ID of the user to remove

Examples:
  # Remove user with ID 789 from resource pool with ID 123
  metalcloud-cli resource-pool remove-user 123 789

  # Remove user using alias
  metalcloud-cli rp rm-user 456 789

```
metalcloud-cli resource-pool remove-user <pool_id> <user_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for remove-user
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

* [metalcloud-cli resource-pool](metalcloud-cli_resource-pool.md)	 - Manage resource pools and their associated resources

