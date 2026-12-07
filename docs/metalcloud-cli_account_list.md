## metalcloud-cli account list

List all accounts in the system

### Synopsis

List all accounts in the MetalCloud platform.

This command displays a table of all accounts including their ID, name, status, 
creation date, and other relevant information. The output can be formatted as 
JSON, YAML, or table format.

Required Permissions:
  - users:read

Examples:
  # List all accounts in table format
  metalcloud-cli account list

  # List all accounts in JSON format  
  metalcloud-cli account list -o json

  # List all accounts using alias
  metalcloud-cli accounts ls

  # List archived accounts (excluded by default)
  metalcloud-cli account list --archived

```
metalcloud-cli account list [flags]
```

### Options

```
      --archived[=true|false]   List archived accounts (excluded by default).
  -h, --help[=true|false]       help for list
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

* [metalcloud-cli account](metalcloud-cli_account.md)	 - Manage user accounts and account-related operations

