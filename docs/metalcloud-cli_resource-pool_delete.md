## metalcloud-cli resource-pool delete

Delete a resource pool

### Synopsis

Delete a resource pool by its ID.

This command permanently removes a resource pool from the system. The resource pool
must be empty (no assigned users, servers, or subnet pools) before it can be deleted.

Arguments:
  pool_id    The numeric ID of the resource pool to delete

Examples:
  # Delete resource pool with ID 123
  metalcloud-cli resource-pool delete 123

  # Delete using alias
  metalcloud-cli rp rm 456

Note: This operation is irreversible. Ensure the resource pool is no longer needed
before deletion.

```
metalcloud-cli resource-pool delete <pool_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete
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

