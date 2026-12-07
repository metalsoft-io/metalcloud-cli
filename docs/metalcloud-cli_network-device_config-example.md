## metalcloud-cli network-device config-example

Generate example configuration template for network devices

### Synopsis

Generate an example JSON configuration template that can be used to create
or update network devices. This template includes all available configuration
options with example values and documentation.

The generated template can be saved to a file and modified as needed for actual
device configuration.

Examples:
  # Display example configuration
  metalcloud-cli network-device config-example -f json

  # Save example to file
  metalcloud-cli network-device config-example -f json > device-config.json

```
metalcloud-cli network-device config-example [flags]
```

### Options

```
  -h, --help[=true|false]   help for config-example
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

* [metalcloud-cli network-device](metalcloud-cli_network-device.md)	 - Manage network devices (switches) in the infrastructure

