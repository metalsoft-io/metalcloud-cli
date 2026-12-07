## metalcloud-cli os-template

Manage OS templates for server deployments

### Synopsis

Manage OS templates used for server deployments.

OS templates define the operating system, installation method, device configuration,
and associated assets needed to deploy operating systems on servers. Templates can
be created from scratch, cloned from repositories, or imported from external sources.

Available commands:
  list                List all available OS templates
  get                 Show detailed information about a specific template
  create              Create a new OS template from JSON configuration
  update              Update an existing OS template
  delete              Delete an OS template
  get-credentials     Show default credentials for a template
  get-assets          List all assets associated with a template
  list-repo           List templates available in a remote repository
  create-from-repo    Create a template by cloning from a repository
  list-directory      List templates available in a local directory
  create-from-directory
                      Create a template from a local directory
  clone               Clone an existing template
  export              Export a template and its assets to a zip archive
  import              Import a template from a zip archive
  example-create      Show example JSON for creating templates

### Options

```
  -h, --help[=true|false]   help for os-template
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
* [metalcloud-cli os-template clone](metalcloud-cli_os-template_clone.md)	 - Clone an existing OS template
* [metalcloud-cli os-template create](metalcloud-cli_os-template_create.md)	 - Create a new OS template from JSON configuration
* [metalcloud-cli os-template create-from-directory](metalcloud-cli_os-template_create-from-directory.md)	 - Create a new OS template from a local directory
* [metalcloud-cli os-template create-from-repo](metalcloud-cli_os-template_create-from-repo.md)	 - Create a new OS template by cloning from a repository
* [metalcloud-cli os-template delete](metalcloud-cli_os-template_delete.md)	 - Delete an OS template
* [metalcloud-cli os-template example-create](metalcloud-cli_os-template_example-create.md)	 - Show example JSON for creating OS templates
* [metalcloud-cli os-template export](metalcloud-cli_os-template_export.md)	 - Export an OS template and its assets to a zip archive
* [metalcloud-cli os-template get](metalcloud-cli_os-template_get.md)	 - Show detailed information about a specific OS template
* [metalcloud-cli os-template get-assets](metalcloud-cli_os-template_get-assets.md)	 - List all assets associated with an OS template
* [metalcloud-cli os-template get-credentials](metalcloud-cli_os-template_get-credentials.md)	 - Show default credentials for an OS template
* [metalcloud-cli os-template import](metalcloud-cli_os-template_import.md)	 - Import an OS template from a zip archive
* [metalcloud-cli os-template list](metalcloud-cli_os-template_list.md)	 - List all available OS templates
* [metalcloud-cli os-template list-directory](metalcloud-cli_os-template_list-directory.md)	 - List available OS templates from a local directory
* [metalcloud-cli os-template list-repo](metalcloud-cli_os-template_list-repo.md)	 - List available OS templates from a remote repository
* [metalcloud-cli os-template set-status](metalcloud-cli_os-template_set-status.md)	 - Set the status of an OS template
* [metalcloud-cli os-template update](metalcloud-cli_os-template_update.md)	 - Update an existing OS template

