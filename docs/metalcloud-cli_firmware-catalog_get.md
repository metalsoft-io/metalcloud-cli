## metalcloud-cli firmware-catalog get

Get detailed information about a specific firmware catalog

### Synopsis

Get detailed information about a specific firmware catalog.

This command displays comprehensive information about a firmware catalog including:
- Basic metadata (name, description, vendor, creation date)
- Configuration details (update type, server types, vendor systems)
- Repository information for offline catalogs
- Available firmware packages and their versions
- Download/upload status and statistics

Arguments:
  firmware_catalog_id    The ID of the firmware catalog to retrieve

Examples:
  metalcloud-cli firmware-catalog get 12345
  metalcloud-cli fw-catalog show dell-r640-catalog

```
metalcloud-cli firmware-catalog get firmware_catalog_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for get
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

* [metalcloud-cli firmware-catalog](metalcloud-cli_firmware-catalog.md)	 - Manage firmware catalogs for server hardware updates

