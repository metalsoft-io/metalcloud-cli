## metalcloud-cli server-type list

List all available server types

### Synopsis

List all available server types with their hardware specifications.

This command displays server types in a tabular format showing key hardware 
characteristics including CPU count, RAM, storage, network interfaces, and GPU information.

The output includes:
- Server type ID and name
- Processor specifications (count, speed, names)
- Memory configuration (RAM in GB)
- Storage information (disk count)
- Network interface details
- GPU count (if applicable)

Examples:
  # List all server types
  metalcloud server-type list

  # List server types (using alias)
  metalcloud server-type ls

Required Permissions:
  - Server Types Read

Output Format:
  The command outputs data in table format by default. Use global output flags
  to change the format (--output json, --output yaml, etc.).

```
metalcloud-cli server-type list [flags]
```

### Options

```
  -h, --help[=true|false]   help for list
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

* [metalcloud-cli server-type](metalcloud-cli_server-type.md)	 - Manage server types and hardware configurations

