## metalcloud-cli server re-register

Re-register an existing server

### Synopsis

Re-register an existing server in MetalSoft.

This command initiates the re-registration process for a server that is already
registered in the system. This is typically used when a server needs to be
re-discovered or when its configuration has changed.

Required Arguments:
  server_id              The ID of the server to re-register

Examples:
  # Re-register server with ID 123
  metalcloud-cli server re-register 123


```
metalcloud-cli server re-register server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for re-register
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

