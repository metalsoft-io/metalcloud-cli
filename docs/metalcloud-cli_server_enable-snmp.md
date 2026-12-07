## metalcloud-cli server enable-snmp

Enable SNMP on server

### Synopsis

Enable SNMP on server.

This command enables SNMP (Simple Network Management Protocol) monitoring
on the specified server, allowing network management systems to collect
server metrics and status information.

Required Arguments:
  server_id              The ID of the server to enable SNMP on

Examples:
  # Enable SNMP for server with ID 123
  metalcloud-cli server enable-snmp 123


```
metalcloud-cli server enable-snmp server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for enable-snmp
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

