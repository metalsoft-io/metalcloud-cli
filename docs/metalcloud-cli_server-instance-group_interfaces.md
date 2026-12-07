## metalcloud-cli server-instance-group interfaces

List the interfaces of a server instance group

### Synopsis

List all network interfaces of a server instance group.

Required Arguments:
  server_instance_group_id  The numeric ID of the server instance group

Optional Flags:
  --filter-infrastructure-id strings     Filter by infrastructure ID. Repeatable or comma-separated.
  --filter-service-status strings        Filter by service status.
  --filter-config-deploy-status strings  Filter by the deploy status of the pending configuration.
  --filter-config-deploy-type strings    Filter by the deploy type of the pending configuration.

Examples:
  metalcloud-cli server-instance-group interfaces 1234
  metalcloud-cli ig ifaces 1234 --filter-service-status active

```
metalcloud-cli server-instance-group interfaces server_instance_group_id [flags]
```

### Options

```
      --filter-config-deploy-status strings   Filter by the deploy status of the pending configuration.
      --filter-config-deploy-type strings     Filter by the deploy type of the pending configuration.
      --filter-infrastructure-id strings      Filter by infrastructure ID.
      --filter-service-status strings         Filter by service status.
  -h, --help[=true|false]                     help for interfaces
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

* [metalcloud-cli server-instance-group](metalcloud-cli_server-instance-group.md)	 - Manage server instance groups within infrastructures

