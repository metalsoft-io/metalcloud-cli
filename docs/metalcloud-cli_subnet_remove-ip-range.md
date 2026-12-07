## metalcloud-cli subnet remove-ip-range

Remove an IP range from a subnet

### Synopsis

Remove one IP range from a subnet.

The subnet's current revision is sent as the If-Match entity tag, so a
concurrent change is rejected instead of being overwritten.

Required Arguments:
  subnet_id    The ID of the subnet
  range_id     The ID of the IP range to remove (see 'subnet ip-ranges subnet_id')

Examples:
  metalcloud-cli subnet remove-ip-range 123 7

```
metalcloud-cli subnet remove-ip-range subnet_id range_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for remove-ip-range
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

* [metalcloud-cli subnet](metalcloud-cli_subnet.md)	 - Manage network subnets and IP address pools

