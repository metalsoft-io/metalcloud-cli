## metalcloud-cli drive snapshot restore

Restore a drive to a specific snapshot

### Synopsis

Restore a drive to the state captured by a specific snapshot.

Arguments:
  infrastructure_id_or_label    The ID or label of the infrastructure
  drive_id                     The unique identifier of the drive

Required Flags:
  --name string                 The name of the snapshot to restore to

Examples:
  # Restore a drive to a snapshot
  metalcloud-cli drive snapshot restore my-infrastructure 12345 --name my-snapshot

```
metalcloud-cli drive snapshot restore infrastructure_id_or_label drive_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for restore
      --name string         Name of the snapshot to restore to.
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

* [metalcloud-cli drive snapshot](metalcloud-cli_drive_snapshot.md)	 - Manage drive snapshots

