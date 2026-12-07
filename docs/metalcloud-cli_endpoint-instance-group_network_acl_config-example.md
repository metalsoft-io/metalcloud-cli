## metalcloud-cli endpoint-instance-group network acl config-example

Print an example security rule configuration

### Synopsis

Print an example configuration that can be edited and passed to
'endpoint-instance-group network acl add --config-source'.

Examples:
  metalcloud-cli endpoint-instance-group network acl config-example > rule.json
  metalcloud-cli eig net acl config-example -f yaml

```
metalcloud-cli endpoint-instance-group network acl config-example [flags]
```

### Options

```
  -h, --help[=true|false]   help for config-example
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

* [metalcloud-cli endpoint-instance-group network acl](metalcloud-cli_endpoint-instance-group_network_acl.md)	 - Manage the security rules of a network connection

