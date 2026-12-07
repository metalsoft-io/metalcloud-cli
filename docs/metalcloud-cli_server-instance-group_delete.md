## metalcloud-cli server-instance-group delete

Delete a server instance group from an infrastructure

### Synopsis

Delete a server instance group from an infrastructure.

This command permanently removes a server instance group and all its associated instances
from the infrastructure. This action cannot be undone.

Arguments:
  server_instance_group_id  The numeric ID of the server instance group to delete

Warning: This operation will delete all server instances within the group and cannot be reversed.

Examples:
  # Delete server instance group with ID 1234
  metalcloud-cli server-instance-group delete 1234

  # Using alias
  metalcloud-cli ig rm 1234

```
metalcloud-cli server-instance-group delete server_instance_group_id [flags]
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

* [metalcloud-cli server-instance-group](metalcloud-cli_server-instance-group.md)	 - Manage server instance groups within infrastructures

