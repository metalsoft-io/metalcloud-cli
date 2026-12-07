## metalcloud-cli server-cleanup-policy get

Get detailed information about a specific server cleanup policy

### Synopsis

Get detailed information about a specific server cleanup policy by its ID.

This command retrieves and displays comprehensive information about a server cleanup
policy including its configuration, schedule, retention settings, and associated
maintenance actions.

Arguments:
  policy-id    The unique identifier of the server cleanup policy to retrieve.
               This can be either the numeric ID or the policy name.

Output Format:
  By default, output is formatted as a detailed table. Use global flags to change output format:
  --format=json    JSON output (recommended for programmatic use)
  --format=yaml    YAML output
  --format=csv     CSV output (limited detail)

Required Permissions:
  - server_cleanup_policies:read

Examples:
  # Get policy details by numeric ID
  metalcloud-cli server-cleanup-policy get 12345

  # Get policy details by name
  metalcloud-cli server-cleanup-policy get "weekly-maintenance"

  # Get policy details in JSON format
  metalcloud-cli scp get 12345 --format=json

  # Using alias commands
  metalcloud-cli srv-cp show policy-name

```
metalcloud-cli server-cleanup-policy get <policy-id> [flags]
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

* [metalcloud-cli server-cleanup-policy](metalcloud-cli_server-cleanup-policy.md)	 - Manage server cleanup policies for automated server maintenance

