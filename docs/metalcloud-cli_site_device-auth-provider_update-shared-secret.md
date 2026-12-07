## metalcloud-cli site device-auth-provider update-shared-secret

Rotate the shared secret for a device auth provider

### Synopsis

Rotate the shared secret used to encrypt communication with the auth server.
The provider must be in 'maintenance' or 'disabled' status and must have no
network devices linked to it.

```
metalcloud-cli site device-auth-provider update-shared-secret provider_id_or_label [flags]
```

### Options

```
  -h, --help[=true|false]   help for update-shared-secret
      --secret string       The new shared secret value.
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

* [metalcloud-cli site device-auth-provider](metalcloud-cli_site_device-auth-provider.md)	 - Manage device authentication providers (e.g. TACACS+)

