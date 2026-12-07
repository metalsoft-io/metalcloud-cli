## metalcloud-cli vm power-status

Check current power state of a VM

### Synopsis

Check the current power status of a virtual machine. Returns the current 
power state such as 'running', 'stopped', 'suspended', or 'unknown'.

Arguments:
  vm_id          Required. The unique identifier of the virtual machine.

Examples:
  # Check power status of VM
  metalcloud-cli vm power-status 12345

```
metalcloud-cli vm power-status vm_id [flags]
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

* [metalcloud-cli vm](metalcloud-cli_vm.md)	 - Manage virtual machines lifecycle and configuration

