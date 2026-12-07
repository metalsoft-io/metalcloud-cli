## metalcloud-cli server-instance-group instances

List all server instances within a server instance group

### Synopsis

List all server instances within a server instance group.

This command displays all server instances that belong to a specific server instance group,
showing their individual configurations, status, and resource assignments.

Arguments:
  server_instance_group_id  The numeric ID of the server instance group to list instances from

Examples:
  # List all instances in server instance group 1234
  metalcloud-cli server-instance-group instances 1234

  # Using alias
  metalcloud-cli ig instances-ls 1234

```
metalcloud-cli server-instance-group instances server_instance_group_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for instances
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

