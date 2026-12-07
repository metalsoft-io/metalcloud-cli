## metalcloud-cli server firmware fetch-versions

Fetch available firmware versions for a server

### Synopsis

Fetch available firmware versions for a server.

This command retrieves and displays all available firmware versions for the 
specified server's components. This helps identify which firmware updates 
are available before performing upgrades.

Required Arguments:
  server_id              The ID of the server to query

Examples:
  # Fetch available firmware versions for server with ID 123
  metalcloud-cli server firmware fetch-versions 123


```
metalcloud-cli server firmware fetch-versions server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for fetch-versions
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

* [metalcloud-cli server firmware](metalcloud-cli_server_firmware.md)	 - Server firmware management

