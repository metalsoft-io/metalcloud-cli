## metalcloud-cli

MetalCloud CLI

### Synopsis

A CLI for interacting with MetalSoft instance.

This CLI requires the correct version of the CLI to be used with the MetalCloud instance of compatible version.

```
metalcloud-cli [flags]
```

### Options

```
  -k, --api_key string                      MetalCloud API token (msat_...), or a legacy API key (<user id>:<key>), which works only until it expires
  -c, --config string                       Config file path
  -d, --debug[=true|false]                  Set to enable debug logging
  -e, --endpoint string                     MetalCloud API endpoint
  -f, --format string                       Output format. Supported values are 'text','csv','md','json','yaml'. (default "text")
  -h, --help[=true|false]                   help for metalcloud-cli
  -i, --insecure_skip_verify[=true|false]   Set to allow insecure transport
  -l, --log_file string                     Log file path
      --service-account-token-file string   Sign in as a service account with the provider token in this file (or set METALCLOUD_SERVICE_ACCOUNT_TOKEN_FILE).
  -v, --verbosity string                    Log level verbosity (default "INFO")
      --version[=true|false]                Display version information
```

### SEE ALSO

* [metalcloud-cli account](metalcloud-cli_account.md)	 - Manage user accounts and account-related operations
* [metalcloud-cli ai](metalcloud-cli_ai.md)	 - MetalSoft AI assistant
* [metalcloud-cli auth](metalcloud-cli_auth.md)	 - Manage authentication settings
* [metalcloud-cli bucket](metalcloud-cli_bucket.md)	 - Manage S3-compatible object storage buckets
* [metalcloud-cli configuration](metalcloud-cli_configuration.md)	 - Global platform configuration management
* [metalcloud-cli container](metalcloud-cli_container.md)	 - Manage provisioned containers
* [metalcloud-cli container-instance](metalcloud-cli_container-instance.md)	 - Manage container instances within infrastructures
* [metalcloud-cli container-instance-group](metalcloud-cli_container-instance-group.md)	 - Manage container instance groups within infrastructures
* [metalcloud-cli container-type](metalcloud-cli_container-type.md)	 - Manage container types
* [metalcloud-cli custom-iso](metalcloud-cli_custom-iso.md)	 - Manage custom ISO images for server provisioning
* [metalcloud-cli device-config-template](metalcloud-cli_device-config-template.md)	 - Manage device configuration templates and profiles
* [metalcloud-cli dhcp-reservation](metalcloud-cli_dhcp-reservation.md)	 - Manage site DHCP reservations
* [metalcloud-cli dns-zone](metalcloud-cli_dns-zone.md)	 - DNS Zone management
* [metalcloud-cli drive](metalcloud-cli_drive.md)	 - Manage drives within infrastructures
* [metalcloud-cli email-template](metalcloud-cli_email-template.md)	 - Email template management
* [metalcloud-cli endpoint](metalcloud-cli_endpoint.md)	 - Endpoint management
* [metalcloud-cli endpoint-instance](metalcloud-cli_endpoint-instance.md)	 - Endpoint instance management
* [metalcloud-cli endpoint-instance-group](metalcloud-cli_endpoint-instance-group.md)	 - Endpoint instance group management
* [metalcloud-cli event](metalcloud-cli_event.md)	 - Manage and monitor system events
* [metalcloud-cli extension](metalcloud-cli_extension.md)	 - Manage platform extensions for workflows, applications, and actions
* [metalcloud-cli extension-instance](metalcloud-cli_extension-instance.md)	 - Manage extension instances within infrastructure deployments
* [metalcloud-cli external-connection](metalcloud-cli_external-connection.md)	 - External connection management
* [metalcloud-cli external-system](metalcloud-cli_external-system.md)	 - External system management
* [metalcloud-cli fabric](metalcloud-cli_fabric.md)	 - Manage network fabrics
* [metalcloud-cli file-share](metalcloud-cli_file-share.md)	 - Manage file shares for infrastructure resources
* [metalcloud-cli firmware-baseline](metalcloud-cli_firmware-baseline.md)	 - Manage firmware baselines for consistent hardware configurations
* [metalcloud-cli firmware-binary](metalcloud-cli_firmware-binary.md)	 - Manage individual firmware binary files and packages
* [metalcloud-cli firmware-catalog](metalcloud-cli_firmware-catalog.md)	 - Manage firmware catalogs for server hardware updates
* [metalcloud-cli infrastructure](metalcloud-cli_infrastructure.md)	 - Manage infrastructure resources and configurations
* [metalcloud-cli job](metalcloud-cli_job.md)	 - Manage MetalCloud jobs and job execution
* [metalcloud-cli job-group](metalcloud-cli_job-group.md)	 - Manage MetalCloud job groups and group operations
* [metalcloud-cli license](metalcloud-cli_license.md)	 - Manage the system license
* [metalcloud-cli logical-network](metalcloud-cli_logical-network.md)	 - Manage logical networks within fabrics
* [metalcloud-cli logical-network-interconnect](metalcloud-cli_logical-network-interconnect.md)	 - Logical network interconnect management
* [metalcloud-cli logical-network-profile](metalcloud-cli_logical-network-profile.md)	 - Manage logical network profiles for network configuration templates
* [metalcloud-cli login](metalcloud-cli_login.md)	 - Sign in through the browser
* [metalcloud-cli logout](metalcloud-cli_logout.md)	 - End the saved session and forget it
* [metalcloud-cli network-configuration](metalcloud-cli_network-configuration.md)	 - Manage network configuration templates
* [metalcloud-cli network-device](metalcloud-cli_network-device.md)	 - Manage network devices (switches) in the infrastructure
* [metalcloud-cli network-device-controller](metalcloud-cli_network-device-controller.md)	 - Network device controller management
* [metalcloud-cli network-endpoint-group](metalcloud-cli_network-endpoint-group.md)	 - Network endpoint group management
* [metalcloud-cli network-fabric-interconnect](metalcloud-cli_network-fabric-interconnect.md)	 - Network fabric interconnect management
* [metalcloud-cli os-template](metalcloud-cli_os-template.md)	 - Manage OS templates for server deployments
* [metalcloud-cli permission](metalcloud-cli_permission.md)	 - Permission management
* [metalcloud-cli point-to-point-link](metalcloud-cli_point-to-point-link.md)	 - Manage point-to-point links between network interfaces
* [metalcloud-cli quota-profile](metalcloud-cli_quota-profile.md)	 - Quota Profile management
* [metalcloud-cli resource-pool](metalcloud-cli_resource-pool.md)	 - Manage resource pools and their associated resources
* [metalcloud-cli role](metalcloud-cli_role.md)	 - Manage user roles and permissions
* [metalcloud-cli route-domain](metalcloud-cli_route-domain.md)	 - Manage route domains (tenant VRFs)
* [metalcloud-cli scheduled-job](metalcloud-cli_scheduled-job.md)	 - Manage scheduled jobs
* [metalcloud-cli secret](metalcloud-cli_secret.md)	 - Manage encrypted secrets for secure credential storage
* [metalcloud-cli server](metalcloud-cli_server.md)	 - Server management
* [metalcloud-cli server-cleanup-policy](metalcloud-cli_server-cleanup-policy.md)	 - Manage server cleanup policies for automated server maintenance
* [metalcloud-cli server-instance](metalcloud-cli_server-instance.md)	 - Manage individual server instances
* [metalcloud-cli server-instance-group](metalcloud-cli_server-instance-group.md)	 - Manage server instance groups within infrastructures
* [metalcloud-cli server-registration-profile](metalcloud-cli_server-registration-profile.md)	 - Manage server registration profiles
* [metalcloud-cli server-type](metalcloud-cli_server-type.md)	 - Manage server types and hardware configurations
* [metalcloud-cli site](metalcloud-cli_site.md)	 - Manage sites (datacenters) and their configurations
* [metalcloud-cli storage](metalcloud-cli_storage.md)	 - Manage storage pools and related resources
* [metalcloud-cli subnet](metalcloud-cli_subnet.md)	 - Manage network subnets and IP address pools
* [metalcloud-cli template-asset](metalcloud-cli_template-asset.md)	 - Manage template assets for OS templates
* [metalcloud-cli user](metalcloud-cli_user.md)	 - Manage user accounts and their properties
* [metalcloud-cli variable](metalcloud-cli_variable.md)	 - Manage variables for infrastructure configuration
* [metalcloud-cli version](metalcloud-cli_version.md)	 - Display CLI version, configuration details, and environment information
* [metalcloud-cli vm](metalcloud-cli_vm.md)	 - Manage virtual machines lifecycle and configuration
* [metalcloud-cli vm-instance](metalcloud-cli_vm-instance.md)	 - Manage individual VM instances within infrastructures
* [metalcloud-cli vm-instance-group](metalcloud-cli_vm-instance-group.md)	 - Manage VM instance groups within infrastructures
* [metalcloud-cli vm-pool](metalcloud-cli_vm-pool.md)	 - Manage virtual machine pools and their resources
* [metalcloud-cli vm-type](metalcloud-cli_vm-type.md)	 - Manage VM types and configurations

