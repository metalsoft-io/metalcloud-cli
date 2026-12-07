## metalcloud-cli container-instance-group interface

Get one network interface of a group

### Synopsis

Get detailed information about one network interface of a container instance group.

Required Arguments:
  infrastructure_id_or_label   The ID or the label of the infrastructure
  container_instance_group_id  The numeric ID of the container instance group
  interface_id                 The numeric ID of the interface

Examples:
  # Get interface 3 of group 77
  metalcloud-cli container-instance-group interface my-infra 77 3

  # Using the alias
  metalcloud-cli cig get-interface 1234 77 3

```
metalcloud-cli container-instance-group interface infrastructure_id_or_label container_instance_group_id interface_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for interface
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

* [metalcloud-cli container-instance-group](metalcloud-cli_container-instance-group.md)	 - Manage container instance groups within infrastructures

