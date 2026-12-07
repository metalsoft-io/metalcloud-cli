## metalcloud-cli network-configuration device-template create

Create a new network device configuration template with specified configuration

### Synopsis

Create a new network device configuration template using configuration provided via JSON file or pipe.

Required Flags:
  --config-source   Source of configuration data (required)
                   Values: 'pipe' for stdin input, or path to JSON file

Use the 'config-example' command to generate an example configuration:

  {
    "action": "add-global-config",
    "networkType": "underlay",
    "networkDeviceDriver": "junos",
    "networkDevicePosition": "all",
    "remoteNetworkDevicePosition": "all",
    "bgpNumbering": "numbered",
    "bgpLinkConfiguration": "disabled",
    "executionType": "cli",
    "libraryLabel": "string",
    "preparation": "string",
    "configuration": "string"
  }

Note: Preparation and configuration fields need to be base64 encoded when submitted.

Examples:
  # Create template from JSON file
  metalcloud-cli network-configuration device-template create --config-source template.json

  # Create template from pipe input
  cat template.json | metalcloud-cli network-configuration device-template create --config-source pipe

  # Create template with inline JSON
  echo '{"networkDevicePosition":"all","remoteNetworkDevicePosition":"all"}' | metalcloud-cli nc dt create --config-source pipe

```
metalcloud-cli network-configuration device-template create [flags]
```

### Options

```
      --config-source string   Source of the new network device configuration template. Can be 'pipe' or path to a JSON file.
  -h, --help[=true|false]      help for create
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

