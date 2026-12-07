## metalcloud-cli os-template get-assets

List all assets associated with an OS template

### Synopsis

Display all assets associated with a specific OS template.

This command retrieves and displays detailed information about all assets
(files, scripts, configuration files, etc.) that are associated with an
OS template. These assets are used during the deployment process.

Required arguments:
  os_template_id    The numeric ID of the template

The output includes:
  - Asset ID (unique identifier)
  - Usage (build_source_image, build_component, etc.)
  - Filename and MIME type
  - File size
  - Creation timestamp

Examples:
  # List assets for template with ID 123
  metalcloud-cli os-template get-assets 123
  
  # List assets using alias
  metalcloud-cli templates assets 456

```
metalcloud-cli os-template get-assets <os_template_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-assets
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

* [metalcloud-cli os-template](metalcloud-cli_os-template.md)	 - Manage OS templates for server deployments

