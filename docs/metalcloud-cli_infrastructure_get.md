## metalcloud-cli infrastructure get

Show detailed information about a specific infrastructure

### Synopsis

Display comprehensive details about a specific infrastructure including its configuration, 
status, resources, and deployment information.

The infrastructure can be identified by either its numeric ID or its label (name).

Arguments:
  infrastructure_id_or_label  The ID (numeric) or label (string) of the infrastructure

Examples:
  # Get infrastructure details by ID
  metalcloud-cli infrastructure get 123

  # Get infrastructure details by label
  metalcloud-cli infrastructure get "my-web-cluster"

  # Show infrastructure details (alias)
  metalcloud-cli infrastructure show production-env

```
metalcloud-cli infrastructure get infrastructure_id_or_label [flags]
```

### Options

```
  -h, --help[=true|false]   help for get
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

* [metalcloud-cli infrastructure](metalcloud-cli_infrastructure.md)	 - Manage infrastructure resources and configurations

