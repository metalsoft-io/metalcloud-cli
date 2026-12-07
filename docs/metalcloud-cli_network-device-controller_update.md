## metalcloud-cli network-device-controller update

Update a network device controller

### Synopsis

Update the settings of a network device controller.

Required Arguments:
  controller_id_or_identifier   The ID or identifier (hostname) of the controller

Required Flags:
  --config-source string        Source of the updated configuration. Can be 'pipe' or path to a JSON/YAML file.

Examples:
  metalcloud network-device-controller update 7 --config-source update.json
  echo '{"description":"new description"}' | metalcloud ndc update ndfc-controller-01 --config-source pipe

```
metalcloud-cli network-device-controller update controller_id_or_identifier [flags]
```

### Options

```
      --config-source string   Source of the updated controller configuration. Can be 'pipe' or path to a JSON/YAML file.
  -h, --help[=true|false]      help for update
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

