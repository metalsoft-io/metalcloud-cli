## metalcloud-cli site

Manage sites (datacenters) and their configurations

### Synopsis

Manage sites (datacenters) including creation, configuration updates, agent management, and decommissioning.

Sites represent physical datacenters or locations where infrastructure is deployed. Each site can contain
multiple servers, agents, and has its own configuration parameters.

Available Commands:
  list           List all sites with their basic information
  get            Retrieve detailed information about a specific site
  create         Create a new site with the specified name
  update         Update site properties like label/name
  decommission   Archive a site and mark it as inactive
  agents         List all agents deployed in a specific site
  get-config     Retrieve the configuration settings for a site
  update-config  Update site configuration using JSON input
  statistics     Show aggregated statistics for all sites
  registry-urls  List the container registry URLs available for site agents

Examples:
  # List all sites
  metalcloud-cli site list

  # Get details for a specific site
  metalcloud-cli site get "site-01"
  metalcloud-cli site get 12345

  # Create a new site
  metalcloud-cli site create "new-datacenter"

  # Update site configuration from file
  metalcloud-cli site update-config site-01 --config-source config.json

### Options

```
  -h, --help[=true|false]   help for site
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
* [metalcloud-cli site agents](metalcloud-cli_site_agents.md)	 - List all agents deployed in a specific site
* [metalcloud-cli site create](metalcloud-cli_site_create.md)	 - Create a new site with the specified name
* [metalcloud-cli site decommission](metalcloud-cli_site_decommission.md)	 - Archive a site and mark it as inactive
* [metalcloud-cli site device-auth-provider](metalcloud-cli_site_device-auth-provider.md)	 - Manage device authentication providers (e.g. TACACS+)
* [metalcloud-cli site dhcp-oob-reservations](metalcloud-cli_site_dhcp-oob-reservations.md)	 - Manage DHCP Option82 OOB IP reservations for a site
* [metalcloud-cli site get](metalcloud-cli_site_get.md)	 - Retrieve detailed information about a specific site
* [metalcloud-cli site get-config](metalcloud-cli_site_get-config.md)	 - Retrieve the configuration settings for a site
* [metalcloud-cli site list](metalcloud-cli_site_list.md)	 - List all sites with their basic information
* [metalcloud-cli site one-liner](metalcloud-cli_site_one-liner.md)	 - Get the site controller agent install script
* [metalcloud-cli site registry-urls](metalcloud-cli_site_registry-urls.md)	 - List the container registry URLs available for site agents
* [metalcloud-cli site statistics](metalcloud-cli_site_statistics.md)	 - Show aggregated statistics for all sites
* [metalcloud-cli site update](metalcloud-cli_site_update.md)	 - Update site properties like label/name
* [metalcloud-cli site update-config](metalcloud-cli_site_update-config.md)	 - Update site configuration using JSON input

