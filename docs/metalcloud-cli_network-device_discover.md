## metalcloud-cli network-device discover

Discover and inventory network device interfaces and configuration

### Synopsis

Initiate discovery process for a network device to automatically detect and
inventory its interfaces, hardware components, and software configuration.

This process connects to the device using its management interface and gathers
detailed information about:
- Physical interfaces and their status
- Hardware components and capabilities
- Software version and configuration
- VLAN and networking setup

By default all discovery types are run (hardware, software, ports). Use --target
to restrict discovery to specific types; repeat the flag for more than one.
Discovered data is persisted to the device inventory.

Arguments:
  network_device_id   The unique identifier of the network device to discover

Flags:
  --target strings   Discovery type(s) to run: hardware, software, ports.
                     Repeatable. Defaults to all three.

Examples:
  # Full discovery (hardware, software and ports)
  metalcloud-cli network-device discover 12345

  # Discover only the ports
  metalcloud-cli network-device discover 12345 --target ports

  # Discover hardware and software only
  metalcloud-cli network-device discover 12345 --target hardware --target software

  # Using alias
  metalcloud-cli switch discover 12345

```
metalcloud-cli network-device discover <network_device_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for discover
      --target strings      Discovery type(s) to run: hardware, software, ports. Repeatable. Defaults to all three.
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

