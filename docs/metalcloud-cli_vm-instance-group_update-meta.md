## metalcloud-cli vm-instance-group update-meta

Update the metadata of a VM instance group

### Synopsis

Update the metadata (tags) of a VM instance group.

Required Arguments:
  infrastructure_id_or_label  The ID or the label of the infrastructure
  vm_instance_group_id        The numeric ID of the VM instance group

Required Flags:
  --config-source string  Source of the group metadata updates.
                          Can be 'pipe' or path to a JSON/YAML file.

Examples:
  # Update the tags from a file
  metalcloud-cli vm-instance-group update-meta my-infra 67890 --config-source meta.json

  # Update the tags from stdin
  echo '{"tags":["prod"]}' | metalcloud-cli vmg edit-meta 12345 67890 --config-source pipe

```
metalcloud-cli vm-instance-group update-meta infrastructure_id_or_label vm_instance_group_id [flags]
```

### Options

```
      --config-source string   Source of the VM instance group metadata updates. Can be 'pipe' or path to a JSON/YAML file.
  -h, --help[=true|false]      help for update-meta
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

* [metalcloud-cli vm-instance-group](metalcloud-cli_vm-instance-group.md)	 - Manage VM instance groups within infrastructures

