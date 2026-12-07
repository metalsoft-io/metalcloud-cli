## metalcloud-cli network-configuration device-template list-libraries

List all template libraries and their template counts

### Synopsis

List every distinct library label across all network device configuration
templates, with the number of templates in each library.

Examples:
  # List all libraries
  metalcloud-cli network-configuration device-template list-libraries

  # As JSON
  metalcloud-cli nc dt list-libraries -f json

```
metalcloud-cli network-configuration device-template list-libraries [flags]
```

### Options

```
  -h, --help[=true|false]   help for list-libraries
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

* [metalcloud-cli network-configuration device-template](metalcloud-cli_network-configuration_device-template.md)	 - Manage network devices configuration templates

