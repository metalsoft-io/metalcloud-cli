## metalcloud-cli vm

Manage virtual machines lifecycle and configuration

### Synopsis

Comprehensive virtual machine management commands for controlling VM power states,
configuration updates, and monitoring. Supports operations like start, stop, reboot,
status checking, and configuration updates through JSON files or pipes.

Available Commands:
  list           List all VMs with optional filtering
  get            Retrieve detailed VM information and configuration
  power-status   Check current power state of a VM
  start          Power on a VM
  shutdown       Gracefully shutdown or force stop a VM  
  reboot         Restart a VM
  update         Update VM configuration from JSON file or pipe
  console-info   Get remote console connection details

Examples:
  metalcloud-cli vm list
  metalcloud-cli vm get 12345
  metalcloud-cli vm start 12345
  metalcloud-cli vm update 12345 --config-source config.json
  cat vm-config.json | metalcloud-cli vm update 12345 --config-source pipe

### Options

```
  -h, --help[=true|false]   help for vm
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
* [metalcloud-cli vm console-info](metalcloud-cli_vm_console-info.md)	 - Get VM remote console connection details
* [metalcloud-cli vm get](metalcloud-cli_vm_get.md)	 - Retrieve detailed VM information and configuration
* [metalcloud-cli vm list](metalcloud-cli_vm_list.md)	 - List all virtual machines with optional filtering
* [metalcloud-cli vm power-status](metalcloud-cli_vm_power-status.md)	 - Check current power state of a VM
* [metalcloud-cli vm reboot](metalcloud-cli_vm_reboot.md)	 - Restart a virtual machine
* [metalcloud-cli vm shutdown](metalcloud-cli_vm_shutdown.md)	 - Gracefully shutdown or force stop a VM
* [metalcloud-cli vm start](metalcloud-cli_vm_start.md)	 - Power on a virtual machine
* [metalcloud-cli vm update](metalcloud-cli_vm_update.md)	 - Update VM configuration from JSON file or pipe

