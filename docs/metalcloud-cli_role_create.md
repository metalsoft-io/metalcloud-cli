## metalcloud-cli role create

Create a new role with specified permissions

### Synopsis

Create a new role with specified permissions in the MetalCloud platform.

This command creates a new role based on configuration provided through a JSON file
or piped input. The role configuration must include a label and permissions list.
Description is optional but recommended for clarity.

Required configuration fields:
  label         Human-readable name for the role
  permissions   Array of permission strings

Optional configuration fields:
  description   Detailed description of the role's purpose

Flags:
  --config-source string   Required. Source of the role configuration.
                          Can be 'pipe' for stdin input or path to a JSON file.

Configuration format (JSON):
{
  "label": "Custom Admin Role",
  "description": "Administrative role with full system access",
  "permissions": ["roles:read", "roles:write", "users:read", "users:write"]
}

Examples:
  # Create role from JSON file
  metalcloud-cli role create --config-source role-config.json

  # Create role using piped JSON
  echo '{"label": "Editor", "permissions": ["content:read", "content:write"]}' | metalcloud-cli role create --config-source pipe

  # Create role with multiple permissions from file
  metalcloud-cli role new --config-source /path/to/role.json

```
metalcloud-cli role create [flags]
```

### Options

```
      --config-source string   Source of the role configuration. Can be 'pipe' or path to a JSON file.
  -h, --help[=true|false]      help for create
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

* [metalcloud-cli role](metalcloud-cli_role.md)	 - Manage user roles and permissions

