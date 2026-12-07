## metalcloud-cli vm-pool delete

Delete a VM pool permanently

### Synopsis

Delete a virtual machine pool permanently from the environment.

This command removes the VM pool configuration and disconnects it from the hypervisor
management system. This action cannot be undone.

WARNING: Deleting a VM pool does not affect the actual virtual machines or hosts
in the hypervisor environment - only the MetalCloud management connection is removed.

ARGUMENTS:
  vm_pool_id       The numeric ID of the VM pool to delete

EXAMPLES:
  # Delete VM pool with ID 123
  metalcloud-cli vm-pool delete 123

```
metalcloud-cli vm-pool delete vm_pool_id [flags]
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

* [metalcloud-cli vm-pool](metalcloud-cli_vm-pool.md)	 - Manage virtual machine pools and their resources

