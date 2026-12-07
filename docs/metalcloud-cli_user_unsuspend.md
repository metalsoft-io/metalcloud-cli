## metalcloud-cli user unsuspend

Unsuspend a user account to restore access

### Synopsis

Unsuspend a previously suspended user account to restore their access to the system.

This command reverses the suspend operation, allowing the user to log in and access
the system again. All user data and settings are preserved during suspend/unsuspend.

Arguments:
  user_id                 The numeric ID of the user to unsuspend

Examples:
  metalcloud-cli user unsuspend 12345
  metalcloud-cli user enable 12345

```
metalcloud-cli user unsuspend user_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for unsuspend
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

