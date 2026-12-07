## metalcloud-cli bucket

Manage S3-compatible object storage buckets

### Synopsis

Comprehensive bucket management commands for S3-compatible object storage.

This command group provides complete lifecycle management for buckets including:
- Creating and deleting buckets
- Listing buckets with filtering capabilities
- Retrieving bucket details and configuration
- Updating bucket configuration and metadata
- Managing bucket credentials

All commands require appropriate permissions and operate within the context of an infrastructure.

### Options

```
  -h, --help[=true|false]   help for bucket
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

* [metalcloud-cli](metalcloud-cli.md)	 - MetalCloud CLI
* [metalcloud-cli bucket config-info](metalcloud-cli_bucket_config-info.md)	 - Get configuration information for a bucket
* [metalcloud-cli bucket create](metalcloud-cli_bucket_create.md)	 - Create a new bucket with specified configuration
* [metalcloud-cli bucket delete](metalcloud-cli_bucket_delete.md)	 - Delete a bucket and all its contents
* [metalcloud-cli bucket get](metalcloud-cli_bucket_get.md)	 - Get detailed information about a specific bucket
* [metalcloud-cli bucket get-credentials](metalcloud-cli_bucket_get-credentials.md)	 - Get access credentials for a bucket
* [metalcloud-cli bucket list](metalcloud-cli_bucket_list.md)	 - List all buckets in an infrastructure
* [metalcloud-cli bucket update-config](metalcloud-cli_bucket_update-config.md)	 - Update bucket configuration with new settings
* [metalcloud-cli bucket update-meta](metalcloud-cli_bucket_update-meta.md)	 - Update bucket metadata and custom properties

