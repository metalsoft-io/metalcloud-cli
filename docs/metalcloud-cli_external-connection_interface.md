## metalcloud-cli external-connection interface

External connection interface management

### Synopsis

Manage the network device interfaces that make up an external connection.

Commands: list, get, add, update, remove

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

* [metalcloud-cli external-connection](metalcloud-cli_external-connection.md)	 - External connection management
* [metalcloud-cli external-connection interface add](metalcloud-cli_external-connection_interface_add.md)	 - Add an interface to an external connection
* [metalcloud-cli external-connection interface get](metalcloud-cli_external-connection_interface_get.md)	 - Get one interface of an external connection
* [metalcloud-cli external-connection interface list](metalcloud-cli_external-connection_interface_list.md)	 - List the interfaces of an external connection
* [metalcloud-cli external-connection interface remove](metalcloud-cli_external-connection_interface_remove.md)	 - Remove an interface from an external connection
* [metalcloud-cli external-connection interface update](metalcloud-cli_external-connection_interface_update.md)	 - Update an interface of an external connection

