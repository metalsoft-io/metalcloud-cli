## metalcloud-cli extension site-config get

Get the configuration values for an extension on a site

### Synopsis

Get the configuration variable values for an extension on a specific site.

Arguments:
  extension_id_or_label    The unique ID or label of the extension
  site_id_or_label         The unique ID or label of the site

Examples:
  metalcloud extension site-config get 12345 1
  metalcloud extension site-config get my-workflow-v1 my-site

```
metalcloud-cli extension site-config get extension_id_or_label site_id_or_label [flags]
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

* [metalcloud-cli extension site-config](metalcloud-cli_extension_site-config.md)	 - Manage per-site configuration for extensions

