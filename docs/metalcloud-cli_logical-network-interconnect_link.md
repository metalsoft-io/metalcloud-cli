## metalcloud-cli logical-network-interconnect link

Logical network interconnect link management

### Synopsis

Manage the logical networks linked to a logical network interconnect.

Commands: list, get, add, remove

### Options

```
  -h, --help[=true|false]   help for link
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

* [metalcloud-cli logical-network-interconnect](metalcloud-cli_logical-network-interconnect.md)	 - Logical network interconnect management
* [metalcloud-cli logical-network-interconnect link add](metalcloud-cli_logical-network-interconnect_link_add.md)	 - Link a logical network to a logical network interconnect
* [metalcloud-cli logical-network-interconnect link get](metalcloud-cli_logical-network-interconnect_link_get.md)	 - Get one link of a logical network interconnect
* [metalcloud-cli logical-network-interconnect link list](metalcloud-cli_logical-network-interconnect_link_list.md)	 - List the links of a logical network interconnect
* [metalcloud-cli logical-network-interconnect link remove](metalcloud-cli_logical-network-interconnect_link_remove.md)	 - Remove a link from a logical network interconnect

