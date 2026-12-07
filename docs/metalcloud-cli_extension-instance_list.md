## metalcloud-cli extension-instance list

List all extension instances in an infrastructure

### Synopsis

List all extension instances deployed within a specific infrastructure.

This command displays all extension instances that are currently deployed or configured
within the specified infrastructure. Extension instances represent active deployments
of extensions (workflows, applications, or actions) with their current status,
configuration, and input variables.

The output includes instance details such as:
- Instance ID and label
- Associated extension information
- Current status and state
- Input variables and configuration
- Deployment timestamps

Arguments:
  infrastructure_id_or_label    The unique ID or label of the infrastructure

Examples:
  # List extension instances by infrastructure ID
  metalcloud extension-instance list 12345
  
  # List extension instances by infrastructure label
  metalcloud extension-instance list production-infrastructure
  
  # List instances in staging environment
  metalcloud extension-instance ls staging-env

```
metalcloud-cli extension-instance list infrastructure_id_or_label [flags]
```

### Options

```
      --filter-config-deploy-status strings   Filter extension instances by config deploy status
      --filter-config-deploy-type strings     Filter extension instances by config deploy type
      --filter-extension-id strings           Filter extension instances by extension ID
      --filter-service-status strings         Filter extension instances by service status
  -h, --help[=true|false]                     help for list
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

* [metalcloud-cli extension-instance](metalcloud-cli_extension-instance.md)	 - Manage extension instances within infrastructure deployments

