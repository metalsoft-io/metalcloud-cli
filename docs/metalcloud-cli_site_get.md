## metalcloud-cli site get

Retrieve detailed information about a specific site

### Synopsis

Retrieve detailed information about a specific site (datacenter) including configuration, 
status, and metadata.

This command fetches comprehensive information about a site including its ID, name, label,
creation date, status, and any associated configuration parameters. You can specify the
site by either its ID (numeric) or name (string).

Required Arguments:
  site_id_or_name    Site identifier (ID or name) to retrieve information for

Required Permissions:
  sites:read - Permission to view site information

Examples:
  # Get site details by name
  metalcloud-cli site get "datacenter-01"

  # Get site details by ID
  metalcloud-cli site get 12345

  # Get site details with JSON output
  metalcloud-cli site get "datacenter-01" --format json

```
metalcloud-cli site get site_id_or_name [flags]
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

* [metalcloud-cli site](metalcloud-cli_site.md)	 - Manage sites (datacenters) and their configurations

