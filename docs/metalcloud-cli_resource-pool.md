## metalcloud-cli resource-pool

Manage resource pools and their associated resources

### Synopsis

Manage resource pools and their associated resources including users, servers, and subnet pools.

Resource pools are logical groupings of infrastructure resources that can be assigned to users
for organizing and controlling access to compute, network, and storage resources.

Available commands:
  list              List all resource pools
  get               Get detailed information about a specific resource pool
  create            Create a new resource pool
  update            Update an existing resource pool
  delete            Delete a resource pool
  list-for-user     List the resource pools a user has access to
  get-users         List users with access to a resource pool
  add-user          Grant a user access to a resource pool
  remove-user       Revoke user access from a resource pool
  get-servers       List servers assigned to a resource pool
  add-server        Add a server to a resource pool
  remove-server     Remove a server from a resource pool
  get-subnet-pools  List subnet pools assigned to a resource pool
  add-subnet-pool   Add a subnet pool to a resource pool
  remove-subnet-pool Remove a subnet pool from a resource pool

Examples:
  # List all resource pools
  metalcloud-cli resource-pool list

  # Create a new resource pool
  metalcloud-cli resource-pool create --label "Production Pool" --description "Pool for production workloads"

  # Add a server to a resource pool
  metalcloud-cli resource-pool add-server 123 456

### Options

```
  -h, --help[=true|false]   help for resource-pool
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
* [metalcloud-cli resource-pool add-server](metalcloud-cli_resource-pool_add-server.md)	 - Add a server to a resource pool
* [metalcloud-cli resource-pool add-subnet-pool](metalcloud-cli_resource-pool_add-subnet-pool.md)	 - Add a subnet pool to a resource pool
* [metalcloud-cli resource-pool add-user](metalcloud-cli_resource-pool_add-user.md)	 - Grant a user access to a resource pool
* [metalcloud-cli resource-pool create](metalcloud-cli_resource-pool_create.md)	 - Create a new resource pool
* [metalcloud-cli resource-pool delete](metalcloud-cli_resource-pool_delete.md)	 - Delete a resource pool
* [metalcloud-cli resource-pool get](metalcloud-cli_resource-pool_get.md)	 - Get detailed information about a specific resource pool
* [metalcloud-cli resource-pool get-servers](metalcloud-cli_resource-pool_get-servers.md)	 - List servers assigned to a resource pool
* [metalcloud-cli resource-pool get-subnet-pools](metalcloud-cli_resource-pool_get-subnet-pools.md)	 - List subnet pools assigned to a resource pool
* [metalcloud-cli resource-pool get-users](metalcloud-cli_resource-pool_get-users.md)	 - List users with access to a resource pool
* [metalcloud-cli resource-pool list](metalcloud-cli_resource-pool_list.md)	 - List all resource pools with optional filtering and pagination
* [metalcloud-cli resource-pool list-for-user](metalcloud-cli_resource-pool_list-for-user.md)	 - List the resource pools a user has access to
* [metalcloud-cli resource-pool remove-server](metalcloud-cli_resource-pool_remove-server.md)	 - Remove a server from a resource pool
* [metalcloud-cli resource-pool remove-subnet-pool](metalcloud-cli_resource-pool_remove-subnet-pool.md)	 - Remove a subnet pool from a resource pool
* [metalcloud-cli resource-pool remove-user](metalcloud-cli_resource-pool_remove-user.md)	 - Revoke user access from a resource pool
* [metalcloud-cli resource-pool update](metalcloud-cli_resource-pool_update.md)	 - Update an existing resource pool

