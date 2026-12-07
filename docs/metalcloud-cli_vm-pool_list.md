## metalcloud-cli vm-pool list

List all VM pools with optional filtering

### Synopsis

List all virtual machine pools in the environment with optional filtering by type.

This command displays a table showing VM pool details including ID, site, name, type, 
management host and port, and current status.

FLAGS:
  --filter-type    Filter results by VM pool type (can be used multiple times)
                   Available types: vmware, hyperv, kvm, xen

EXAMPLES:
  # List all VM pools
  metalcloud-cli vm-pool list

  # List only VMware pools
  metalcloud-cli vm-pool list --filter-type vmware

  # List VMware and Hyper-V pools
  metalcloud-cli vm-pool list --filter-type vmware --filter-type hyperv

```
metalcloud-cli vm-pool list [flags]
```

### Options

```
      --filter-type strings   Filter the result by VM pool type (e.g., vmware, hyperv, etc).
  -h, --help[=true|false]     help for list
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

