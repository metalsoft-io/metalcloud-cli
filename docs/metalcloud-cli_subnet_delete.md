## metalcloud-cli subnet delete

Delete a subnet

### Synopsis

Delete a subnet from the MetalCloud infrastructure.

This command permanently removes a subnet and all its associated configuration.
The subnet must not be in use by any resources before it can be deleted.

Arguments:
  subnet_id    The ID of the subnet to delete

Warning: This operation is irreversible. Ensure the subnet is not being used by any
infrastructure components before deletion.

Examples:
  metalcloud-cli subnet delete 123
  metalcloud-cli subnets rm 456
  metalcloud-cli net delete 789

```
metalcloud-cli subnet delete subnet_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete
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

* [metalcloud-cli subnet](metalcloud-cli_subnet.md)	 - Manage network subnets and IP address pools

