## metalcloud-cli vm-pool cluster-host-statistics

Show the resource usage statistics of one cluster host

### Synopsis

Show the RAM, disk and GPU usage of a single cluster host of a VM pool.

In the tabular formats (text, csv, md) the GPU list is flattened into a single
column; json and yaml return the full statistics object.

Required Arguments:
  vm_pool_id       The numeric ID of the VM pool
  host_id          The numeric ID of the cluster host

Examples:
  # Show statistics for cluster host 456 of VM pool 123
  metalcloud-cli vm-pool cluster-host-statistics 123 456

```
metalcloud-cli vm-pool cluster-host-statistics vm_pool_id host_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for cluster-host-statistics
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

