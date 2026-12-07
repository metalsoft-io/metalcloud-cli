## metalcloud-cli external-connection logical-network

External connection logical network management

### Synopsis

Manage the logical networks attached to an external connection.

Commands: list, get, add, remove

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

* [metalcloud-cli external-connection](metalcloud-cli_external-connection.md)	 - External connection management
* [metalcloud-cli external-connection logical-network add](metalcloud-cli_external-connection_logical-network_add.md)	 - Attach a logical network to an external connection
* [metalcloud-cli external-connection logical-network get](metalcloud-cli_external-connection_logical-network_get.md)	 - Get one logical network attachment of an external connection
* [metalcloud-cli external-connection logical-network list](metalcloud-cli_external-connection_logical-network_list.md)	 - List the logical networks of an external connection
* [metalcloud-cli external-connection logical-network remove](metalcloud-cli_external-connection_logical-network_remove.md)	 - Detach a logical network from an external connection

