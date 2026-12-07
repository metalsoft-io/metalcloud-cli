## metalcloud-cli logical-network allocation-strategy remove

Remove an allocation strategy

### Synopsis

Remove one allocation strategy from a logical network.

Required Arguments:
  logical_network_id The ID of the logical network
  family       One of: ipv4, ipv6, vlan, vni, pkey, zone
  strategy_id  The ID of the allocation strategy

Examples:
  metalcloud logical-network allocation-strategy remove 12 ipv4 3

```
metalcloud-cli logical-network allocation-strategy remove logical_network_id family strategy_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for remove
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

* [metalcloud-cli logical-network allocation-strategy](metalcloud-cli_logical-network_allocation-strategy.md)	 - Manage logical network allocation strategies

