## metalcloud-cli route-domain allocation-strategy add

Add an allocation strategy

### Synopsis

Add an allocation strategy to a route domain.

Required Arguments:
  route_domain_id The ID of the route domain
  family       One of: l3-vlan, l3-vni, vrf

Required Flags:
  --config-source string   Source of the strategy configuration. Can be 'pipe' or path to a JSON/YAML file.

Examples:
  metalcloud route-domain allocation-strategy add 12 l3-vlan --config-source strategy.json
  echo '{"kind":"auto","scope":{"kind":"global"}}' | metalcloud route-domain allocation-strategy add 12 l3-vlan --config-source pipe

```
metalcloud-cli route-domain allocation-strategy add route_domain_id family [flags]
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

* [metalcloud-cli route-domain allocation-strategy](metalcloud-cli_route-domain_allocation-strategy.md)	 - Manage route domain allocation strategies

