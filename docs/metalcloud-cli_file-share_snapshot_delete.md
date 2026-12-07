## metalcloud-cli file-share snapshot delete

Delete a snapshot by name

### Synopsis

Delete a specific snapshot by name for a file share within an infrastructure.

Arguments:
  infrastructure_id_or_label    The ID or label of the infrastructure
  file_share_id                The unique identifier of the file share

Required Flags:
  --name string                 The name of the snapshot to delete

Examples:
  # Delete a snapshot by name
  metalcloud-cli file-share snapshot delete my-infrastructure 12345 --name my-snapshot

```
metalcloud-cli file-share snapshot delete infrastructure_id_or_label file_share_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete
      --name string         Name of the snapshot to delete.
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

* [metalcloud-cli file-share snapshot](metalcloud-cli_file-share_snapshot.md)	 - Manage file share snapshots

