## metalcloud-cli extension

Manage platform extensions for workflows, applications, and actions

### Synopsis

Manage platform extensions including workflows, applications, and actions.

Extensions are modular components that extend the platform's functionality. They can be:
- workflows: Define automated sequences of operations
- applications: Provide custom application deployment logic
- actions: Implement specific operational tasks

Extension lifecycle includes draft, active, suspended, and archived states. Only active
extensions are available for use across the platform.

Available Commands:
  list                List and filter extensions
  get                 Retrieve detailed extension information
  create              Create new extension from definition
  update              Modify existing extension properties
  activate            Activate a draft or suspended extension
  suspend             Temporarily disable an active extension
  archive             Deactivate an active extension
  delete              Permanently delete an extension
  site-config         Manage per-site configuration for extensions
  list-repo           List extensions available in a remote repository
  create-from-repo    Create extension by cloning from a repository

Deprecated Commands:
  publish             Deprecated - use activate instead

Examples:
  metalcloud extension list --filter-kind workflow --filter-status active
  metalcloud extension create my-workflow workflow "Custom deployment workflow" --definition-source definition.json
  metalcloud extension update ext123 "Updated Name" "New description"
  metalcloud extension activate ext123
  metalcloud extension delete ext123

### Options

```
  -h, --help[=true|false]   help for extension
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
* [metalcloud-cli extension activate](metalcloud-cli_extension_activate.md)	 - Activate a draft or suspended extension
* [metalcloud-cli extension archive](metalcloud-cli_extension_archive.md)	 - Deactivate an active extension and make it unavailable
* [metalcloud-cli extension create](metalcloud-cli_extension_create.md)	 - Create new extension from definition
* [metalcloud-cli extension create-from-repo](metalcloud-cli_extension_create-from-repo.md)	 - Create a new extension by cloning from a repository
* [metalcloud-cli extension delete](metalcloud-cli_extension_delete.md)	 - Permanently delete an extension
* [metalcloud-cli extension get](metalcloud-cli_extension_get.md)	 - Retrieve detailed information about a specific extension
* [metalcloud-cli extension list](metalcloud-cli_extension_list.md)	 - List and filter platform extensions
* [metalcloud-cli extension list-repo](metalcloud-cli_extension_list-repo.md)	 - List available extensions from a remote repository
* [metalcloud-cli extension site-config](metalcloud-cli_extension_site-config.md)	 - Manage per-site configuration for extensions
* [metalcloud-cli extension suspend](metalcloud-cli_extension_suspend.md)	 - Suspend an active extension
* [metalcloud-cli extension update](metalcloud-cli_extension_update.md)	 - Modify existing extension properties and definition

