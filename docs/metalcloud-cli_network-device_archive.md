## metalcloud-cli network-device archive

Archive a network device (soft delete with history preservation)

### Synopsis

Archive a network device, which performs a soft delete operation while
preserving the device's operational history and configuration for audit purposes.

Archived devices are no longer active in the infrastructure but their data
is retained for compliance and historical analysis.

Arguments:
  network_device_id   The unique identifier of the network device to archive

Examples:
  # Archive network device
  metalcloud-cli network-device archive 12345

```
metalcloud-cli network-device archive <network_device_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for archive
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

