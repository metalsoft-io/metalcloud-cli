## metalcloud-cli vm-instance-group list

List all VM instance groups in an infrastructure

### Synopsis

List all VM instance groups in an infrastructure.

This command retrieves and displays all VM instance groups that exist within
the specified infrastructure. The output includes group details such as ID,
label, instance count, VM type, and current status.

Required Arguments:
  infrastructure_id_or_label  The ID or the label of the infrastructure

Examples:
  # List all VM instance groups in infrastructure 12345
  metalcloud-cli vm-instance-group list 12345

  # List groups by infrastructure label
  metalcloud-cli vmg ls my-infra

```
metalcloud-cli vm-instance-group list infrastructure_id_or_label [flags]
```

### Options

```
  -h, --help[=true|false]   help for list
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

* [metalcloud-cli vm-instance-group](metalcloud-cli_vm-instance-group.md)	 - Manage VM instance groups within infrastructures

