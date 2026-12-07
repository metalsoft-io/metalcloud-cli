## metalcloud-cli network-device breakout get-config

Get the staged configuration of a breakout

### Synopsis

Display the breakout groups staged for the next deploy, together with the
optimistic-lock revision of the configuration buffer.

Required Arguments:
  network_device_id   The numeric id or label of the network device
  breakout_id         The numeric id of the breakout

Examples:
  # Show the staged breakout groups of breakout 7
  metalcloud-cli network-device breakout get-config 12345 7

```
metalcloud-cli network-device breakout get-config <network_device_id> <breakout_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-config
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

* [metalcloud-cli network-device breakout](metalcloud-cli_network-device_breakout.md)	 - Manage the port breakouts of a network device

