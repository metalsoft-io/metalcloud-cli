## metalcloud-cli external-connection logical-network get

Get one logical network attachment of an external connection

### Synopsis

Get the details of a single external connection logical network attachment.

Required Arguments:
  external_connection_id_or_label   The ID or label of the external connection
  id                                The ID of the attachment (not the logical network ID)

Examples:
  metalcloud external-connection logical-network get 12 3

```
metalcloud-cli external-connection logical-network get external_connection_id_or_label id [flags]
```

### Options

```
  -h, --help[=true|false]   help for get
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

* [metalcloud-cli external-connection logical-network](metalcloud-cli_external-connection_logical-network.md)	 - External connection logical network management

