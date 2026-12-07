## metalcloud-cli server drift acknowledge

Acknowledge a configuration drift entry of a server

### Synopsis

Mark one configuration drift entry of a server as reviewed, recording who
acknowledged it and when.

Required Arguments:
  server_id              The ID of the server
  drift_id               The ID of the drift entry

Examples:
  # Acknowledge drift entry 9 of server 123
  metalcloud-cli server drift acknowledge 123 9


```
metalcloud-cli server drift acknowledge server_id drift_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for acknowledge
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

* [metalcloud-cli server drift](metalcloud-cli_server_drift.md)	 - Inspect the configuration drift of a server

