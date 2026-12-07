## metalcloud-cli job

Manage MetalCloud jobs and job execution

### Synopsis

Manage MetalCloud jobs and job execution.

Jobs in MetalCloud represent asynchronous operations that are executed by the system.
These commands allow you to list, view, and monitor job execution status and details.

Available Commands:
  list           List jobs with optional filtering and sorting
  get            Get detailed information about a specific job
  skip           Skip a pending or running job
  retry          Retry a failed job
  kill           Kill a running job
  issue-command  Issue an operational command for a job
  exceptions     Get exceptions for a specific job
  statistics     Get job queue statistics
  list-archived  List archived jobs
  get-archived   Get a single archived job
  scheduled-job-functions  List the functions supported by scheduled jobs

Use "metalcloud-cli job [command] --help" for more information about a command.

### Options

```
  -h, --help[=true|false]   help for job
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
* [metalcloud-cli job exceptions](metalcloud-cli_job_exceptions.md)	 - Get exceptions for a specific job
* [metalcloud-cli job get](metalcloud-cli_job_get.md)	 - Get detailed information about a specific job
* [metalcloud-cli job get-archived](metalcloud-cli_job_get-archived.md)	 - Get a single archived job
* [metalcloud-cli job issue-command](metalcloud-cli_job_issue-command.md)	 - Issue an operational command for a job
* [metalcloud-cli job kill](metalcloud-cli_job_kill.md)	 - Kill a running job
* [metalcloud-cli job list](metalcloud-cli_job_list.md)	 - List jobs with optional filtering and sorting
* [metalcloud-cli job list-archived](metalcloud-cli_job_list-archived.md)	 - List archived jobs
* [metalcloud-cli job retry](metalcloud-cli_job_retry.md)	 - Retry a specific job
* [metalcloud-cli job scheduled-job-functions](metalcloud-cli_job_scheduled-job-functions.md)	 - List the functions supported by scheduled jobs
* [metalcloud-cli job skip](metalcloud-cli_job_skip.md)	 - Skip a specific job
* [metalcloud-cli job statistics](metalcloud-cli_job_statistics.md)	 - Get job queue statistics

