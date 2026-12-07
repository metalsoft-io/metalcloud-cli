## metalcloud-cli user resend-email-verification

Resend the e-mail verification message to a user

### Synopsis

Resend the e-mail address verification message to a specific user.

The user receives a new verification link. Use --redirect-url to control where the
user lands after following the link.

Required Arguments:
  user_id                 The numeric ID of the user to notify

Optional Flags:
  --redirect-url          URL the user is redirected to after verifying the address

Examples:
  metalcloud-cli user resend-email-verification 12345
  metalcloud-cli user resend-email-verification 12345 --redirect-url https://metalsoft.io/welcome

```
metalcloud-cli user resend-email-verification user_id [flags]
```

### Options

```
  -h, --help[=true|false]     help for resend-email-verification
      --redirect-url string   URL the user is redirected to after verifying the e-mail address.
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

