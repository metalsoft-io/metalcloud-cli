## metalcloud-cli server firmware update-info

Update firmware information for a server

### Synopsis

Update firmware information for a server.

This command refreshes and updates the firmware information for the specified server,
retrieving the latest firmware details and status from the server's BMC.

Required Arguments:
  server_id              The ID of the server to update firmware information for

Examples:
  # Update firmware information for server with ID 123
  metalcloud-cli server firmware update-info 123


```
metalcloud-cli server firmware update-info server_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for update-info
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

