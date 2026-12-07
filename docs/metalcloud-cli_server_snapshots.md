## metalcloud-cli server snapshots

List the configuration snapshots of a server

### Synopsis

List the configuration snapshots stored for a server.

Required Arguments:
  server_id              The ID of the server

Optional Flags:
  --kind                 Restrict the listing to one snapshot class

Examples:
  # List all snapshots of server 123
  metalcloud-cli server snapshots 123

  # List only the backup snapshots of server 123
  metalcloud-cli server snapshots 123 --kind backup


```
metalcloud-cli server snapshots server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for snapshots
      --kind string         Restrict the listing to one snapshot class.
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

* [metalcloud-cli server](metalcloud-cli_server.md)	 - Server management

