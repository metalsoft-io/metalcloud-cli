## metalcloud-cli logical-network-profile allocation-strategy config-example

Print example allocation strategy configurations

### Synopsis

Print one example create body per strategy kind (auto, manual, ...) for a family.
Edit one of them and pass it to 'add' or 'replace' via --config-source.

Required Arguments:
  family       One of: ipv4, ipv6, vlan, vni, pkey, zone

Examples:
  metalcloud logical-network-profile allocation-strategy config-example ipv4 -f yaml

```
metalcloud-cli logical-network-profile allocation-strategy config-example family [flags]
```

### Options

```
  -h, --help[=true|false]   help for config-example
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

* [metalcloud-cli logical-network-profile allocation-strategy](metalcloud-cli_logical-network-profile_allocation-strategy.md)	 - Manage logical network profile allocation strategies

