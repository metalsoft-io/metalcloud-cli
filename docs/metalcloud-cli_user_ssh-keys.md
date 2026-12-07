## metalcloud-cli user ssh-keys

Display SSH keys for a specific user

### Synopsis

Retrieve and display all SSH keys associated with a specific user account.

This command shows SSH key information including key ID, name, fingerprint, and
creation timestamp. SSH keys are used for authentication when connecting to instances.

Arguments:
  user_id                 The numeric ID of the user whose SSH keys to display

Examples:
  metalcloud-cli user ssh-keys 12345
  metalcloud-cli user get-ssh-keys 12345

```
metalcloud-cli user ssh-keys user_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for ssh-keys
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

* [metalcloud-cli user](metalcloud-cli_user.md)	 - Manage user accounts and their properties

