## metalcloud-cli network-endpoint-group logical-network

Network endpoint group logical network management

### Synopsis

Manage the logical networks attached to a network endpoint group.

Commands: list, get, add, update, remove

### Options

```
  -h, --help[=true|false]   help for logical-network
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

* [metalcloud-cli network-endpoint-group](metalcloud-cli_network-endpoint-group.md)	 - Network endpoint group management
* [metalcloud-cli network-endpoint-group logical-network add](metalcloud-cli_network-endpoint-group_logical-network_add.md)	 - Attach a logical network to a network endpoint group
* [metalcloud-cli network-endpoint-group logical-network get](metalcloud-cli_network-endpoint-group_logical-network_get.md)	 - Get one logical network of a network endpoint group
* [metalcloud-cli network-endpoint-group logical-network list](metalcloud-cli_network-endpoint-group_logical-network_list.md)	 - List the logical networks of a network endpoint group
* [metalcloud-cli network-endpoint-group logical-network remove](metalcloud-cli_network-endpoint-group_logical-network_remove.md)	 - Detach a logical network from a network endpoint group
* [metalcloud-cli network-endpoint-group logical-network update](metalcloud-cli_network-endpoint-group_logical-network_update.md)	 - Update a logical network of a network endpoint group

