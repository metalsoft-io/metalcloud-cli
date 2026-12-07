## metalcloud-cli template-asset delete

Delete a template asset

### Synopsis

Delete an existing template asset by its ID.

Arguments:
  template_asset_id: The unique identifier of the template asset to delete (required)

Examples:
  # Delete template asset with ID 123
  metalcloud-cli template-asset delete 123

  # Using alias
  metalcloud-cli template-asset rm 456

Warning:
This operation is irreversible. The template asset and all its associated data will be permanently removed.

```
metalcloud-cli template-asset delete template_asset_id [flags]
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

* [metalcloud-cli template-asset](metalcloud-cli_template-asset.md)	 - Manage template assets for OS templates

