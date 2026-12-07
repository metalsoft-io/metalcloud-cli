## metalcloud-cli bucket get

Get detailed information about a specific bucket

### Synopsis

Retrieve comprehensive details about a specific bucket within an infrastructure.

This command displays detailed information about a bucket including its configuration,
status, metadata, and other properties. The output provides complete visibility into
the bucket's current state and settings.

Required Arguments:
  infrastructure_id_or_label    The ID or label of the infrastructure
  bucket_id                     The unique identifier of the bucket

Examples:
  # Get details for bucket with ID 42 in infrastructure 100
  metalcloud-cli bucket get 100 42

  # Get details using infrastructure label
  metalcloud-cli bucket get production bucket-abc123

  # Display bucket information
  metalcloud-cli bucket show staging my-bucket-id

```
metalcloud-cli bucket get infrastructure_id_or_label bucket_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for get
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

