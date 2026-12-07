## metalcloud-cli subnet config-example

Display subnet configuration example

### Synopsis

Display a complete example of subnet configuration in JSON format.

This command shows a sample configuration that can be used as a template for creating subnets.
The example includes all available fields with descriptions of their purpose and common values.

The output can be saved to a file and modified for your specific requirements:

Examples:
  metalcloud-cli subnet config-example
  metalcloud-cli subnet config-example > subnet-config.json
  metalcloud-cli subnets config-example | jq . > my-subnet.json

```
metalcloud-cli subnet config-example [flags]
```

### Options

```
  -h, --help[=true|false]   help for config-example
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

