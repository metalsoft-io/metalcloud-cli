## metalcloud-cli endpoint delete

Delete an endpoint

### Synopsis

Delete an endpoint from MetalSoft.

This command permanently removes an endpoint from the system. This action cannot be undone.

Arguments:
  endpoint_id    The unique identifier of the endpoint to delete (required)

Examples:
  metalcloud-cli endpoint delete 123
  metalcloud-cli endpoint rm 456
  metalcloud-cli ep del endpoint-uuid-123

Warning: This operation is irreversible. Make sure you have the correct endpoint ID before proceeding.

```
metalcloud-cli endpoint delete endpoint_id [flags]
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

* [metalcloud-cli endpoint](metalcloud-cli_endpoint.md)	 - Endpoint management

