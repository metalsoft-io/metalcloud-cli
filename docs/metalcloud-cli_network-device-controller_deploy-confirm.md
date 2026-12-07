## metalcloud-cli network-device-controller deploy-confirm

Confirm a pending controller deploy

### Synopsis

Confirm a pending deploy of the configuration generated for a network device
controller, letting it proceed.

Required Arguments:
  controller_id_or_identifier   The ID or identifier (hostname) of the controller

Examples:
  metalcloud network-device-controller deploy-confirm 7

```
metalcloud-cli network-device-controller deploy-confirm controller_id_or_identifier [flags]
```

### Options

```
  -h, --help[=true|false]   help for deploy-confirm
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

* [metalcloud-cli network-device-controller](metalcloud-cli_network-device-controller.md)	 - Network device controller management

