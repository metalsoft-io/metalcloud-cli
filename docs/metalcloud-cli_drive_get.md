## metalcloud-cli drive get

Get detailed information about a specific drive

### Synopsis

Get detailed information about a specific drive within an infrastructure.

This command retrieves comprehensive information about a single drive, including its configuration,
status, metadata, and any associated host assignments.

Arguments:
  infrastructure_id_or_label    The ID or label of the infrastructure
  drive_id                     The unique identifier of the drive

Examples:
  # Get details of a specific drive
  metalcloud-cli drive get my-infrastructure 12345

  # Get drive details using infrastructure ID
  metalcloud-cli drive get 1001 67890

```
metalcloud-cli drive get infrastructure_id_or_label drive_id [flags]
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

* [metalcloud-cli drive](metalcloud-cli_drive.md)	 - Manage drives within infrastructures

