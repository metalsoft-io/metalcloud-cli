## metalcloud-cli logical-network-profile allocation-strategy add

Add an allocation strategy

### Synopsis

Add an allocation strategy to a logical network profile.

Required Arguments:
  logical_network_profile_id The ID of the logical network profile
  family       One of: ipv4, ipv6, vlan, vni, pkey, zone

Required Flags:
  --config-source string   Source of the strategy configuration. Can be 'pipe' or path to a JSON/YAML file.

Examples:
  metalcloud logical-network-profile allocation-strategy add 12 ipv4 --config-source strategy.json
  echo '{"kind":"auto","scope":{"kind":"global"}}' | metalcloud logical-network-profile allocation-strategy add 12 ipv4 --config-source pipe

```
metalcloud-cli logical-network-profile allocation-strategy add logical_network_profile_id family [flags]
```

### Options

```
      --config-source string   Source of the strategy configuration. Can be 'pipe' or path to a JSON/YAML file.
  -h, --help[=true|false]      help for add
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

