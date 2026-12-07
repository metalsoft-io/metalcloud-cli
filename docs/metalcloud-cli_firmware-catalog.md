## metalcloud-cli firmware-catalog

Manage firmware catalogs for server hardware updates

### Synopsis

Manage firmware catalogs for server hardware updates.

Firmware catalogs contain collections of firmware packages and updates for different server models
and hardware components. They can be sourced from vendor catalogs (Dell, HP, Lenovo) and used to
maintain up-to-date firmware across your infrastructure.

Supported vendors:
  • Dell - Using Dell Repository Manager (DRM) XML catalogs
  • HP/HPE - Using Service Pack for ProLiant (SPP) JSON repositories  
  • Lenovo - Using XClarity Administrator (XCA) catalogs

Update types:
  • online - Direct updates from vendor repositories
  • offline - Updates using local mirror repositories

### Options

```
  -h, --help[=true|false]   help for firmware-catalog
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
* [metalcloud-cli firmware-catalog create](metalcloud-cli_firmware-catalog_create.md)	 - Create a new firmware catalog from vendor sources
* [metalcloud-cli firmware-catalog delete](metalcloud-cli_firmware-catalog_delete.md)	 - Delete a firmware catalog
* [metalcloud-cli firmware-catalog get](metalcloud-cli_firmware-catalog_get.md)	 - Get detailed information about a specific firmware catalog
* [metalcloud-cli firmware-catalog list](metalcloud-cli_firmware-catalog_list.md)	 - List all firmware catalogs
* [metalcloud-cli firmware-catalog update](metalcloud-cli_firmware-catalog_update.md)	 - Update an existing firmware catalog

