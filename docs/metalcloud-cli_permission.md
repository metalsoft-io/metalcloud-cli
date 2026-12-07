## metalcloud-cli permission

Permission management

### Synopsis

Permission management commands.

This command group provides management capabilities for permissions including
listing, creating, and deleting permissions.

Available commands:
  - list, create, delete, config-example

Use "metalcloud-cli permission [command] --help" for detailed information about each command.


### Options

```
  -h, --help[=true|false]   help for permission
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
* [metalcloud-cli permission config-example](metalcloud-cli_permission_config-example.md)	 - Show a permission configuration example
* [metalcloud-cli permission create](metalcloud-cli_permission_create.md)	 - Create a new permission
* [metalcloud-cli permission delete](metalcloud-cli_permission_delete.md)	 - Delete a permission
* [metalcloud-cli permission list](metalcloud-cli_permission_list.md)	 - List permissions

