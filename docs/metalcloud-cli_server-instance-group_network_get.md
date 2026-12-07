## metalcloud-cli server-instance-group network get

Get network connection details for a server instance group

### Synopsis

Get network connection details for a server instance group.

This command retrieves and displays detailed information about a specific network connection
associated with a server instance group, including access mode, VLAN configuration, and
redundancy settings.

Arguments:
  server_instance_group_id  The numeric ID of the server instance group
  connection_id            The numeric ID of the network connection to retrieve

Examples:
  # Get details of network connection 5 for server instance group 1234
  metalcloud-cli server-instance-group network get 1234 5

  # Using alias
  metalcloud-cli ig net show 1234 5

```
metalcloud-cli server-instance-group network get server_instance_group_id connection_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for get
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

* [metalcloud-cli server-instance-group network](metalcloud-cli_server-instance-group_network.md)	 - Manage network connections for server instance groups

