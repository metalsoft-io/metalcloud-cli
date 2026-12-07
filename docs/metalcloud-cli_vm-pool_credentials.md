## metalcloud-cli vm-pool credentials

Retrieve authentication credentials for a VM pool

### Synopsis

Retrieve and display the authentication credentials configured for a VM pool.

This command shows the credentials used by MetalCloud to connect to the hypervisor
management interface. Sensitive information like passwords and private keys are
typically masked or encrypted in the output.

ARGUMENTS:
  vm_pool_id       The numeric ID of the VM pool

EXAMPLES:
  # Get credentials for VM pool 123
  metalcloud-cli vm-pool credentials 123

```
metalcloud-cli vm-pool credentials vm_pool_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for credentials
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

