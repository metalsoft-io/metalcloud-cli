## metalcloud-cli network-device enable-syslog

Enable remote syslog forwarding on the network device

### Synopsis

Enable remote syslog forwarding on the network device to send system logs
and events to a centralized syslog server. This helps with centralized
monitoring and troubleshooting.

The device will be configured to forward its system logs, including:
- Interface status changes
- Configuration changes
- System events and errors
- Security events

Arguments:
  network_device_id   The unique identifier of the network device

Examples:
  # Enable syslog forwarding
  metalcloud-cli network-device enable-syslog 12345

  # Using alias
  metalcloud-cli switch enable-syslog 12345

```
metalcloud-cli network-device enable-syslog <network_device_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for enable-syslog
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

