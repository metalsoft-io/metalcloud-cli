## metalcloud-cli infrastructure config-info

Get configuration information for an infrastructure

### Synopsis

Display detailed configuration information for a specific infrastructure including
deployment status, configuration revision, and update timestamps.

This command provides insights into the current configuration state of the infrastructure,
helping to understand deployment progress and configuration changes.

Arguments:
  infrastructure_id_or_label  The ID (numeric) or label (string) of the infrastructure

Examples:
  # Get config info for infrastructure by ID
  metalcloud-cli infrastructure config-info 123

  # Get config info for infrastructure by label
  metalcloud-cli infrastructure config-info "web-cluster"

  # Using the alias
  metalcloud-cli infrastructure get-config-info production-env

```
metalcloud-cli infrastructure config-info infrastructure_id_or_label [flags]
```

### Options

```
  -h, --help[=true|false]   help for config-info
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

