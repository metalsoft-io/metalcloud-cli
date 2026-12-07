## metalcloud-cli server-instance-group network disconnect

Remove a network connection from a server instance group

### Synopsis

Remove a network connection from a server instance group.

This command permanently removes a network connection between a server instance group
and a network. This action cannot be undone and will disconnect all instances in the
group from the specified network.

Arguments:
  server_instance_group_id  The numeric ID of the server instance group
  connection_id            The numeric ID of the network connection to remove

Warning: This operation will disconnect all instances in the group from the network and cannot be reversed.

Examples:
  # Remove network connection 5 from server instance group 1234
  metalcloud-cli server-instance-group network disconnect 1234 5

  # Using alias
  metalcloud-cli ig net rm 1234 5

```
metalcloud-cli server-instance-group network disconnect server_instance_group_id connection_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for disconnect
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

