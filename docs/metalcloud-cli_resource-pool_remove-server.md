## metalcloud-cli resource-pool remove-server

Remove a server from a resource pool

### Synopsis

Remove a server from a resource pool by specifying the resource pool ID and server ID.

This command unassigns a server from a resource pool, removing its association
with that pool. The server will no longer be available to users of this resource pool.

Arguments:
  pool_id     The numeric ID of the resource pool
  server_id   The numeric ID of the server to remove

Examples:
  # Remove server with ID 456 from resource pool with ID 123
  metalcloud-cli resource-pool remove-server 123 456

  # Remove server using alias
  metalcloud-cli rp rm-server 789 101112

```
metalcloud-cli resource-pool remove-server <pool_id> <server_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for remove-server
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

