## metalcloud-cli dns-zone

DNS Zone management

### Synopsis

DNS Zone management commands.

This command group provides comprehensive DNS zone management capabilities including
creation, retrieval, updating, and deletion of DNS zones. DNS zones can be
managed individually with their associated record sets.

Available command categories:
  - Basic operations: list, get, create, update, delete
  - Record management: records (one zone or all zones), record
  - Information: nameservers

Use "metalcloud-cli dns-zone [command] --help" for detailed information about each command.


### Options

```
  -h, --help[=true|false]   help for dns-zone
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

* [metalcloud-cli](metalcloud-cli.md)	 - MetalCloud CLI
* [metalcloud-cli dns-zone create](metalcloud-cli_dns-zone_create.md)	 - Create a new DNS zone
* [metalcloud-cli dns-zone delete](metalcloud-cli_dns-zone_delete.md)	 - Delete a DNS zone
* [metalcloud-cli dns-zone get](metalcloud-cli_dns-zone_get.md)	 - Get detailed DNS zone information
* [metalcloud-cli dns-zone list](metalcloud-cli_dns-zone_list.md)	 - List DNS zones
* [metalcloud-cli dns-zone nameservers](metalcloud-cli_dns-zone_nameservers.md)	 - List the nameservers of a DNS zone
* [metalcloud-cli dns-zone record](metalcloud-cli_dns-zone_record.md)	 - Get a single DNS record set
* [metalcloud-cli dns-zone records](metalcloud-cli_dns-zone_records.md)	 - List DNS record sets
* [metalcloud-cli dns-zone update](metalcloud-cli_dns-zone_update.md)	 - Update DNS zone information

