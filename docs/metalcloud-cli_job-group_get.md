## metalcloud-cli job-group get

Get detailed information about a specific job group

### Synopsis

Get detailed information about a specific job group by its ID.

This command retrieves and displays comprehensive details about a single job group,
including its status, type, execution progress, and all jobs that belong to the group.

Arguments:
  job_group_id (required)    The numeric ID of the job group to retrieve. Must be a valid
                            job group identifier that exists in the system.

The output includes:
  - Job group ID and basic information
  - Current status and type
  - Creation and update timestamps
  - Total number of jobs in the group
  - Individual job details within the group
  - Overall execution progress
  - Associated infrastructure components
  - Error information (if applicable)

Examples:
  # Get details for job group with ID 15
  metalcloud-cli job-group get 15

  # Get job group details (using alias)
  metalcloud-cli job-group show 15

Permissions:
  Requires job queue read permissions to execute this command.

```
metalcloud-cli job-group get job_group_id [flags]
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

* [metalcloud-cli job-group](metalcloud-cli_job-group.md)	 - Manage MetalCloud job groups and group operations

