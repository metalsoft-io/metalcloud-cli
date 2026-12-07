## metalcloud-cli endpoint-instance-group network acl update

Update a security rule of a network connection

### Synopsis

Update a security rule of one network connection of an endpoint instance group.

Required Arguments:
  endpoint_instance_group_id   The numeric ID of the endpoint instance group
  connection_id                The numeric ID of the network connection
  rule_id                      The numeric ID of the security rule

Required Flags:
  --config-source string   Source of the updated rule. Can be 'pipe' or path to a JSON/YAML file.

Examples:
  metalcloud-cli endpoint-instance-group network acl update 12 5 3 --config-source rule.json
  echo '{"forwardingAction":"deny"}' | metalcloud-cli eig net acl update 12 5 3 --config-source pipe

```
metalcloud-cli endpoint-instance-group network acl update endpoint_instance_group_id connection_id rule_id [flags]
```

### Options

```
      --config-source string   Source of the updated rule. Can be 'pipe' or path to a JSON/YAML file.
  -h, --help[=true|false]      help for update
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

