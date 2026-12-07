## metalcloud-cli site one-liner

Get the site controller agent install script

```
metalcloud-cli site one-liner site_id_or_label [flags]
```

### Options

```
      --github-tag string          GitHub tag for deploy-agents.sh script [33m(default: main)[0m
  -h, --help[=true|false]          help for one-liner
      --images-tag string          Docker images tag version [33m(default: auto-detected from system version)[0m
      --inband-mode[=true|false]   Install in inband mode
      --registry string            Container registry URL [33m(default: registry.metalsoft.dev)[0m
      --ssl-hostname string        SSL hostname [33m(default: eveng-qa02.metalcloud.io)[0m
      --tunnel-secret string       MS Tunnel secret for secure connections. When omitted, the configured tunnel shared secret is used.
      --use-podman[=true|false]    Use Podman instead of Docker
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

