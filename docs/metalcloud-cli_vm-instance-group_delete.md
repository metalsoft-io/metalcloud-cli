## metalcloud-cli vm-instance-group delete

Delete a VM instance group

### Synopsis

Delete a VM instance group from an infrastructure.

This command permanently removes a VM instance group and all its instances
from the specified infrastructure. This action is irreversible and will
terminate all running instances within the group.

WARNING: This operation cannot be undone. All data on the VM instances
will be permanently lost unless backed up elsewhere.

Required Arguments:
  infrastructure_id_or_label  The ID or the label of the infrastructure
  vm_instance_group_id        The numeric ID of the VM instance group

Examples:
  # Delete VM instance group 67890 from infrastructure 12345
  metalcloud-cli vm-instance-group delete 12345 67890

  # Delete group using alias
  metalcloud-cli vmg rm my-infra 67890

```
metalcloud-cli vm-instance-group delete infrastructure_id_or_label vm_instance_group_id [flags]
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

* [metalcloud-cli vm-instance-group](metalcloud-cli_vm-instance-group.md)	 - Manage VM instance groups within infrastructures

