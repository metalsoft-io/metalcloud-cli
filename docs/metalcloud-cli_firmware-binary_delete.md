## metalcloud-cli firmware-binary delete

Delete a firmware binary permanently

### Synopsis

Delete a firmware binary permanently.

This command removes a firmware binary registration from the system. This action is irreversible
and will delete all associated metadata and references to the binary file.

Note: This command only removes the binary registration from the system database. If the firmware
binary file is stored externally (e.g., on a remote repository), the actual file will not be
deleted and must be removed separately if needed.

Arguments:
  firmware_binary_id    The numeric ID of the firmware binary to delete

Examples:
  metalcloud-cli firmware-binary delete 67890
  metalcloud-cli fw-binary rm 12345
  metalcloud-cli firmware-bin delete 98765

```
metalcloud-cli firmware-binary delete firmware_binary_id [flags]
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

* [metalcloud-cli firmware-binary](metalcloud-cli_firmware-binary.md)	 - Manage individual firmware binary files and packages

