## metalcloud-cli bucket config-info

Get configuration information for a bucket

### Synopsis

Retrieve detailed configuration information for a specific bucket.

This command displays the current configuration settings of a bucket including
access policies, storage parameters, and other configuration details. This is
useful for reviewing current settings before making updates.

Required Arguments:
  infrastructure_id_or_label    The ID or label of the infrastructure containing the bucket
  bucket_id                     The unique identifier of the bucket

Examples:
  # Get configuration info for bucket with ID 42
  metalcloud-cli bucket config-info 100 42

  # Get config info using infrastructure label
  metalcloud-cli bucket config-info production bucket-abc123

  # Display configuration information using alias
  metalcloud-cli bucket get-config-info staging my-bucket-id

```
metalcloud-cli bucket config-info infrastructure_id_or_label bucket_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for config-info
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

* [metalcloud-cli bucket](metalcloud-cli_bucket.md)	 - Manage S3-compatible object storage buckets

