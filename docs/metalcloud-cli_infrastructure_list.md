## metalcloud-cli infrastructure list

List infrastructures with optional filtering

### Synopsis

List all infrastructures with various filtering options to control visibility and scope.

By default, this command shows only active infrastructures owned by the current user.
Admin and root users see all visible infrastructures instead of being scoped to their
own. Use --show-all to force showing all infrastructures regardless of role.

Flags:
  --show-all      Show infrastructures from all users (requires admin privileges)
  --show-ordered  Include ordered (created but not yet deployed) infrastructures
  --show-deleted  Include deleted infrastructures in the output

Examples:
  # List your active infrastructures
  metalcloud-cli infrastructure list

  # List all infrastructures including ordered and deleted ones
  metalcloud-cli infrastructure list --show-all --show-ordered --show-deleted

  # List only your ordered infrastructures
  metalcloud-cli infrastructure list --show-ordered

  # List all infrastructures from all users (admin only)
  metalcloud-cli infrastructure list --show-all

```
metalcloud-cli infrastructure list [flags...] [flags]
```

### Options

```
  -h, --help[=true|false]           help for list
      --show-all[=true|false]       If set will return all infrastructures.
      --show-deleted[=true|false]   If set will also return deleted infrastructures.
      --show-ordered[=true|false]   If set will also return ordered (created but not deployed) infrastructures.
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

* [metalcloud-cli infrastructure](metalcloud-cli_infrastructure.md)	 - Manage infrastructure resources and configurations

