## metalcloud-cli container-instance-group update-config

Update the pending configuration of a container instance group

### Synopsis

Update the pending configuration of a container instance group.

The current configuration revision is fetched automatically and sent as the
If-Match header, so concurrent modifications are rejected by the API.

Required Arguments:
  infrastructure_id_or_label   The ID or the label of the infrastructure
  container_instance_group_id  The numeric ID of the container instance group

Required Flags:
  --config-source string  Source of the group configuration updates.
                          Can be 'pipe' or path to a JSON/YAML file.

Examples:
  # Update the configuration from a file
  metalcloud-cli container-instance-group update-config my-infra 77 --config-source updates.json

  # Update the label from stdin
  echo '{"label":"web"}' | metalcloud-cli cig edit-config 1234 77 --config-source pipe

```
metalcloud-cli container-instance-group update-config infrastructure_id_or_label container_instance_group_id [flags]
```

### Options

```
      --config-source string   Source of the container instance group configuration updates. Can be 'pipe' or path to a JSON/YAML file.
  -h, --help[=true|false]      help for update-config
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

* [metalcloud-cli container-instance-group](metalcloud-cli_container-instance-group.md)	 - Manage container instance groups within infrastructures

