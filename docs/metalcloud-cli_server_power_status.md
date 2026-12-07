## metalcloud-cli server power status

Get server power status

### Synopsis

Get the current power status of a server.

This command retrieves the current power state of the specified server
from its BMC/IPMI interface.

Required Arguments:
  server_id              The ID of the server to query

Examples:
  # Get power status for server with ID 123
  metalcloud-cli server power status 123


```
metalcloud-cli server power status server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for status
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

* [metalcloud-cli server power](metalcloud-cli_server_power.md)	 - Control server power state

