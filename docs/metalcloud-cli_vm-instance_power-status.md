## metalcloud-cli vm-instance power-status

Get VM instance power status

### Synopsis

Get VM instance power status.

This command retrieves the current power state of a VM instance, indicating
whether it is running, stopped, starting, stopping, or in another power state.

Required Arguments:
  infrastructure_id_or_label  The ID or the label of the infrastructure
  vm_instance_id              The numeric ID of the VM instance

Examples:
  # Get power status of VM instance 67890 in infrastructure 12345
  metalcloud-cli vm-instance power-status 12345 67890

  # Get power status using alias
  metalcloud-cli vm power-status my-infra 67890

```
metalcloud-cli vm-instance power-status infrastructure_id_or_label vm_instance_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for power-status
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

* [metalcloud-cli vm-instance](metalcloud-cli_vm-instance.md)	 - Manage individual VM instances within infrastructures

