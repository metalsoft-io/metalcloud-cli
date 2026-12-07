## metalcloud-cli container start

Power on a container

### Synopsis

Power on a container.

Required Arguments:
  container_id  The numeric ID of the container to power on

Examples:
  # Power on container 100
  metalcloud-cli container start 100

  # Using the alias
  metalcloud-cli containers power-on 100

```
metalcloud-cli container start container_id [flags]
```

### Options

```
  -h, --help[=true|false]   help for start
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

* [metalcloud-cli container](metalcloud-cli_container.md)	 - Manage provisioned containers

