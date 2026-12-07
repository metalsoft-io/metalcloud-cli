## metalcloud-cli job get

Get detailed information about a specific job

### Synopsis

Get detailed information about a specific job by its ID.

This command retrieves and displays comprehensive details about a single job,
including its current status, execution parameters, response data, retry information,
timestamps, and any associated metadata.

Arguments:
  job_id (required)    The numeric ID of the job to retrieve. Must be a valid
                       job identifier that exists in the system.

The output includes:
  - Job ID and basic information
  - Current status and function name
  - Creation, update, and start timestamps
  - Execution parameters and response data
  - Retry count and configuration
  - Duration and performance metrics
  - Associated infrastructure components
  - Job group membership
  - Error information (if applicable)

Examples:
  # Get details for job with ID 12345
  metalcloud-cli job get 12345

  # Get job details (using alias)
  metalcloud-cli job show 12345

Permissions:
  Requires job queue read permissions to execute this command.

```
metalcloud-cli job get job_id [flags]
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

* [metalcloud-cli job](metalcloud-cli_job.md)	 - Manage MetalCloud jobs and job execution

