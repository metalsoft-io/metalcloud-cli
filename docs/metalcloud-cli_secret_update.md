## metalcloud-cli secret update

Update an existing secret

### Synopsis

Update an existing secret with new configuration.

This command updates an existing secret identified by its ID. The updated
configuration must be provided through a JSON file or piped input.

Arguments:
  secret_id          Numeric ID of the secret to update (required)

Required Flags:
  --config-source    Source of the secret configuration updates (required)
                     Can be either 'pipe' for stdin input or a path to a JSON file

The configuration file can contain any combination of updateable fields:
  name     (string)   The secret name (optional)
  value    (string)   The secret value to encrypt (optional)
  usage    (string)   The usage type (optional)

Available usage types:
- credential: For storing passwords, API keys, tokens
- configuration: For storing configuration values
- certificate: For storing SSL/TLS certificates
- ssh_key: For storing SSH keys

Examples:
  # Update a secret from JSON file
  metalcloud-cli secret update 123 --config-source ./updated-secret.json

  # Update secret name and value from stdin
  echo '{"name":"new-api-key","value":"sk-0987654321"}' | metalcloud-cli secret update 456 --config-source pipe

  # Update only the usage type
  metalcloud-cli secret update 789 --config-source ./usage-update.json

Example JSON configuration for update:
  {
    "name": "updated-database-password",
    "value": "new-super-secret-password",
    "usage": "credential"
  }

```
metalcloud-cli secret update secret_id [flags]
```

### Options

```
      --config-source string   Source of the secret configuration updates. Can be 'pipe' or path to a JSON file.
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

* [metalcloud-cli secret](metalcloud-cli_secret.md)	 - Manage encrypted secrets for secure credential storage

