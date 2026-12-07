## metalcloud-cli logical-network-profile get

Get detailed information about a logical network profile

### Synopsis

Get comprehensive details about a specific logical network profile.

This command displays detailed information about a logical network profile including
its configuration, metadata, associated fabric information, and deployment settings.
The profile ID can be obtained from the list command.

Required Arguments:
  logical_network_profile_id    The unique identifier of the profile to retrieve

Examples:
  # Get details for profile ID 12345
  metalcloud-cli logical-network-profile get 12345

  # Get profile details using short alias
  metalcloud-cli lnp show 12345

  # Get profile details for piping to other commands
  metalcloud-cli network-profile get 12345 --output json

```
metalcloud-cli logical-network-profile get logical_network_profile_id [flags]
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

* [metalcloud-cli logical-network-profile](metalcloud-cli_logical-network-profile.md)	 - Manage logical network profiles for network configuration templates

