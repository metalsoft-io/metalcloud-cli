## metalcloud-cli container-instance-group network disconnect

Remove one network connection of a container instance group

### Synopsis

Remove one network connection of a container instance group.

This disconnects every instance of the group from the logical network.

Required Arguments:
  infrastructure_id_or_label   The ID or the label of the infrastructure
  container_instance_group_id  The numeric ID of the container instance group
  connection_id                The numeric ID of the network connection to remove

Examples:
  # Remove network connection 5 of group 77
  metalcloud-cli container-instance-group network disconnect my-infra 77 5

  # Using an alias
  metalcloud-cli cig net rm 1234 77 5

```
metalcloud-cli container-instance-group network disconnect infrastructure_id_or_label container_instance_group_id connection_id [flags]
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

* [metalcloud-cli container-instance-group network](metalcloud-cli_container-instance-group_network.md)	 - Manage the network connections of a container instance group

