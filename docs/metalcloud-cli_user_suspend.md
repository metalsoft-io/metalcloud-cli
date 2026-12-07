## metalcloud-cli user suspend

Suspend a user account temporarily

### Synopsis

Suspend a user account to temporarily prevent access while preserving all data.

Suspending a user prevents them from logging in and accessing the system, but unlike
archiving, this is typically used for temporary restrictions. A reason for suspension
is required for auditing purposes.

Arguments:
  user_id                 The numeric ID of the user to suspend

Required Flags:
  --reason                The reason for suspending the user, recorded as the public comment (required for audit trail)

Optional Flags:
  --reason-type           The type of suspension: unpaid or custom (default "custom")
  --private-comment       A private comment recorded with the suspension

Examples:
  metalcloud-cli user suspend 12345 --reason "Policy violation"
  metalcloud-cli user suspend 12345 --reason "Invoice overdue" --reason-type unpaid --private-comment "Ticket 4521"
  metalcloud-cli user disable 12345 --reason "Account under review"

```
metalcloud-cli user suspend user_id [flags]
```

### Options

```
  -h, --help[=true|false]        help for suspend
      --private-comment string   A private comment recorded with the suspension.
      --reason string            The reason for suspending the user, recorded as the public comment.
      --reason-type string       The type of suspension: unpaid or custom. (default "custom")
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

