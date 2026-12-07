## metalcloud-cli vm console-info

Get VM remote console connection details

### Synopsis

Retrieve remote console connection information for a virtual machine.
This command provides the necessary details to establish a remote console connection
including connection URLs, protocols, and authentication credentials.

Arguments:
  vm_id          Required. The unique identifier of the virtual machine.

Prerequisites:
  - VM must exist and be accessible
  - User must have read permissions for the VM
  - VM must be in a state that supports console access

Examples:
  # Get console connection info for a VM
  metalcloud-cli vm console-info 12345

```
metalcloud-cli vm console-info vm_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for console-info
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

