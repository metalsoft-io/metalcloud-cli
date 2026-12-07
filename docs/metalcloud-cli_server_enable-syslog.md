## metalcloud-cli server enable-syslog

Enable remote syslog for a server

### Synopsis

Enable remote syslog for a server.

This command enables remote syslog forwarding on the specified server,
allowing the server to send system log messages to a remote syslog server
for centralized logging and monitoring.

Required Arguments:
  server_id              The ID of the server to enable syslog on

Examples:
  # Enable syslog for server with ID 123
  metalcloud-cli server enable-syslog 123


```
metalcloud-cli server enable-syslog server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for enable-syslog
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

