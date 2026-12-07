## metalcloud-cli job-group

Manage MetalCloud job groups and group operations

### Synopsis

Manage MetalCloud job groups and group operations.

Job groups in MetalCloud represent collections of related jobs that are executed together
as part of a larger operation. These commands allow you to list, view, and monitor
job group execution status and their constituent jobs.

Available Commands:
  list        List job groups with optional filtering and sorting
  get         Get detailed information about a specific job group
  wait        Wait for a job group to finish executing
  statistics  Get the job counters of a specific job group

Use "metalcloud-cli job-group [command] --help" for more information about a command.

### Options

```
  -h, --help[=true|false]   help for job-group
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
* [metalcloud-cli job-group get](metalcloud-cli_job-group_get.md)	 - Get detailed information about a specific job group
* [metalcloud-cli job-group list](metalcloud-cli_job-group_list.md)	 - List job groups with optional filtering and sorting
* [metalcloud-cli job-group statistics](metalcloud-cli_job-group_statistics.md)	 - Get the job counters of a specific job group
* [metalcloud-cli job-group wait](metalcloud-cli_job-group_wait.md)	 - Wait for a job group to finish executing

