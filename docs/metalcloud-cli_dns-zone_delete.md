## metalcloud-cli dns-zone delete

Delete a DNS zone

### Synopsis

Delete a DNS zone from MetalSoft infrastructure.

This command permanently deletes a DNS zone and all its associated DNS records.
This action cannot be undone, so use with caution.

Required Arguments:
  dns_zone_id           The ID of the DNS zone to delete

Examples:
  # Delete a DNS zone
  metalcloud-cli dns-zone delete 123

  # Delete a DNS zone using alias
  metalcloud-cli dns-zone rm 123


```
metalcloud-cli dns-zone delete dns_zone_id [flags]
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

* [metalcloud-cli dns-zone](metalcloud-cli_dns-zone.md)	 - DNS Zone management

