## metalcloud-cli logical-network-interconnect

Logical network interconnect management

### Synopsis

Manage logical network interconnects: the per-logical-network stretch of a
network fabric interconnect, extending a logical network across the interconnected fabrics.

Command categories:
  Lifecycle:  list, get, create, update, delete, config-example
  Links:      link list|get|add|remove

### Options

```
  -h, --help[=true|false]   help for logical-network-interconnect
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

* [metalcloud-cli](metalcloud-cli.md)	 - MetalCloud CLI
* [metalcloud-cli logical-network-interconnect config-example](metalcloud-cli_logical-network-interconnect_config-example.md)	 - Print an example logical network interconnect create configuration
* [metalcloud-cli logical-network-interconnect create](metalcloud-cli_logical-network-interconnect_create.md)	 - Create a logical network interconnect
* [metalcloud-cli logical-network-interconnect delete](metalcloud-cli_logical-network-interconnect_delete.md)	 - Delete a logical network interconnect
* [metalcloud-cli logical-network-interconnect get](metalcloud-cli_logical-network-interconnect_get.md)	 - Get logical network interconnect details
* [metalcloud-cli logical-network-interconnect link](metalcloud-cli_logical-network-interconnect_link.md)	 - Logical network interconnect link management
* [metalcloud-cli logical-network-interconnect list](metalcloud-cli_logical-network-interconnect_list.md)	 - List logical network interconnects
* [metalcloud-cli logical-network-interconnect update](metalcloud-cli_logical-network-interconnect_update.md)	 - Update a logical network interconnect

