## metalcloud-cli custom-iso get

Get detailed information about a specific custom ISO

### Synopsis

Get detailed information about a specific custom ISO including its configuration,
metadata, size, creation date, and current status.

Arguments:
  custom_iso_id   ID of the custom ISO to retrieve (required)

Required permissions:
  - custom_iso:read

Examples:
  # Get details of custom ISO with ID 12345
  metalcloud-cli custom-iso get 12345
  
  # Show custom ISO details using alias
  metalcloud-cli iso show 12345

```
metalcloud-cli custom-iso get custom_iso_id [flags]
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

* [metalcloud-cli custom-iso](metalcloud-cli_custom-iso.md)	 - Manage custom ISO images for server provisioning

