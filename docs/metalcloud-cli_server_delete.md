## metalcloud-cli server delete

Delete a server

### Synopsis

Delete a server from MetalSoft.

This command permanently removes a server from the MetalSoft system. 
This operation is irreversible and will delete all server information.

Required Arguments:
  server_id              The ID of the server to delete

Examples:
  # Delete server with ID 123
  metalcloud-cli server delete 123

  # Delete server using alias
  metalcloud-cli server rm 123


```
metalcloud-cli server delete server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete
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

