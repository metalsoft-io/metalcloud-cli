package cmd

import (
	"github.com/metalsoft-io/metalcloud-cli/cmd/metalcloud-cli/system"
	"github.com/metalsoft-io/metalcloud-cli/internal/extension"
	"github.com/metalsoft-io/metalcloud-cli/pkg/utils"
	"github.com/spf13/cobra"
)

var (
	extensionFlags = struct {
		definitionSource string
		configSource     string
		filterLabel      []string
		filterName       []string
		filterStatus     []string
		filterKind       []string
		// filterPublic     string
		repoUrl      string
		repoUsername string
		repoPassword string
		name         string
		label        string
	}{}

	extensionCmd = &cobra.Command{
		Use:     "extension [command]",
		Aliases: []string{"ext", "extensions"},
		Short:   "Manage platform extensions for workflows, applications, and actions",
		Long: `Manage platform extensions including workflows, applications, and actions.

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
  metalcloud extension delete ext123`,
	}

	extensionListCmd = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List and filter platform extensions",
		Long: `List and filter platform extensions with various criteria.

This command displays all extensions accessible to your account, including workflows,
applications, and actions. Use filters to narrow down the results based on labels,
names, status, and kind.

Extension kinds:
- workflow: Automated sequences of operations
- application: Custom application deployment logic  
- action: Specific operational tasks

Extension statuses:
- draft: Extension is being developed, not yet active
- active: Extension is published and available for use
- suspended: Extension is suspended and not available for use
- archived: Extension is deactivated and no longer available
- deleted: Extension is deleted

Flags:
  --filter-label strings    Filter by extension labels (can specify multiple)
  --filter-name strings     Filter by extension names (can specify multiple)
  --filter-status strings   Filter by status: draft, active, archived (can specify multiple)
  --filter-kind strings     Filter by kind: workflow, application, action (can specify multiple)

Examples:
  # List all extensions
  metalcloud extension list

  # List only workflow extensions
  metalcloud extension list --filter-kind workflow

  # List active and draft extensions
  metalcloud extension list --filter-status active --filter-status draft

  # List extensions with specific labels
  metalcloud extension list --filter-label production --filter-label critical`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_READ},
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionList(
				cmd.Context(),
				extensionFlags.filterLabel,
				extensionFlags.filterName,
				extensionFlags.filterStatus,
				extensionFlags.filterKind,
				// extensionFlags.filterPublic,
			)
		},
	}

	extensionGetCmd = &cobra.Command{
		Use:     "get extension_id_or_label",
		Aliases: []string{"show"},
		Short:   "Retrieve detailed information about a specific extension",
		Long: `Retrieve detailed information about a specific extension by ID or label.

This command displays comprehensive information about an extension including its
metadata, definition, current status, and configuration. The extension can be
identified by either its unique ID or label.

Arguments:
  extension_id_or_label    The unique ID or label of the extension to retrieve

Examples:
  # Get extension by ID
  metalcloud extension get 12345
  
  # Get extension by label
  metalcloud extension get my-workflow-v1
  
  # Show extension details
  metalcloud extension show production-deployment`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_READ},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionGet(cmd.Context(), args[0])
		},
	}

	extensionCreateCmd = &cobra.Command{
		Use:     "create name kind description",
		Aliases: []string{"new"},
		Short:   "Create new extension from definition",
		Long: `Create a new extension with the specified name, kind, and description.

This command creates a new extension in draft status. The extension definition must be
provided through the --definition-source flag, which accepts either 'pipe' for stdin
input or a path to a JSON file containing the extension definition.

Extension kinds:
- workflow: Automated sequences of operations
- application: Custom application deployment logic
- action: Specific operational tasks

The newly created extension will be in draft status and must be activated with the
'activate' command before it becomes available for use on the platform.

Arguments:
  name          The name of the extension to create
  kind          The extension type (workflow, application, action)
  description   Description of the extension's purpose and functionality

Required Flags:
  --definition-source string   Source of the extension definition (required)
                              Can be 'pipe' for stdin or path to a JSON file

Examples:
  # Create extension from JSON file
  metalcloud extension create my-workflow workflow "Custom deployment workflow" --definition-source workflow.json
  
  # Create extension from stdin
  cat definition.json | metalcloud extension create my-app application "Custom app logic" --definition-source pipe
  
  # Create action extension
  metalcloud extension create cleanup-action action "Cleanup resources" --definition-source ./actions/cleanup.json`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			definition, err := utils.ReadConfigFromPipeOrFile(extensionFlags.definitionSource)
			if err != nil {
				return err
			}

			return extension.ExtensionCreate(cmd.Context(), args[0], args[1], args[2], definition)
		},
	}

	extensionUpdateCmd = &cobra.Command{
		Use:     "update extension_id_or_label [name [description]]",
		Aliases: []string{"edit"},
		Short:   "Modify existing extension properties and definition",
		Long: `Modify existing extension properties including name, description, and definition.

This command allows you to update various properties of an existing extension.
You can update the name, description, and/or the extension definition. All
parameters are optional, allowing you to update only specific properties.

Arguments:
  extension_id_or_label    The unique ID or label of the extension to update
  name                     New name for the extension (optional)
  description              New description for the extension (optional)

Optional Flags:
  --definition-source string   Source of the updated extension definition
                              Can be 'pipe' for stdin or path to a JSON file

Flag Dependencies:
- --definition-source is independent of other parameters
- name and description are positional arguments

Examples:
  # Update only the name
  metalcloud extension update ext123 "New Extension Name"
  
  # Update name and description
  metalcloud extension update ext123 "New Name" "Updated description"
  
  # Update only the definition
  metalcloud extension update ext123 --definition-source updated-definition.json
  
  # Update name, description, and definition
  metalcloud extension update ext123 "New Name" "New description" --definition-source definition.json
  
  # Update definition from stdin
  cat new-definition.json | metalcloud extension update ext123 --definition-source pipe`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.RangeArgs(1, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) > 1 {
				name = args[1]
			}

			description := ""
			if len(args) > 2 {
				description = args[2]
			}

			var definition []byte
			var err error
			if extensionFlags.definitionSource != "" {
				definition, err = utils.ReadConfigFromPipeOrFile(extensionFlags.definitionSource)
				if err != nil {
					return err
				}
			}

			return extension.ExtensionUpdate(cmd.Context(), args[0], name, description, definition)
		},
	}

	extensionListRepoCmd = &cobra.Command{
		Use:     "list-repo",
		Aliases: []string{"ls-repo"},
		Short:   "List available extensions from a remote repository",
		Long: `List all available extensions from a remote repository.

This command retrieves and displays extensions available in a remote repository,
showing their basic information and configuration.

Optional flags:
  --repo-url        URL of the repository to list extensions from
                   Defaults to the official MetalSoft extension repository
  --repo-username   Username for private repository authentication
  --repo-password   Password for private repository authentication

Flag dependencies:
  - If accessing a private repository, both --repo-username and --repo-password
    are required together

Examples:
  # List extensions from default public repository
  metalcloud extension list-repo
  
  # List extensions from a custom repository
  metalcloud extension list-repo --repo-url https://example.com/extensions
  
  # List extensions from private repository
  metalcloud extension list-repo --repo-url https://private.com/extensions \
    --repo-username user --repo-password pass`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_READ},
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionListRepo(cmd.Context(), extensionFlags.repoUrl, extensionFlags.repoUsername, extensionFlags.repoPassword)
		},
	}

	extensionCreateFromRepoCmd = &cobra.Command{
		Use:     "create-from-repo <extension_path>",
		Aliases: []string{"add-from-repo", "clone-from-repo"},
		Short:   "Create a new extension by cloning from a repository",
		Long: `Create a new extension by cloning an existing extension from a repository.

This command downloads and creates a local extension based on an extension
available in a remote repository. You can optionally customize the name
and label during the creation process.

Required arguments:
  extension_path    Path to the extension within the repository
                   Use 'list-repo' command to see available extensions

Optional flags:
  --repo-url        URL of the repository to clone from
                   Defaults to the official MetalSoft extension repository
  --repo-username   Username for private repository authentication  
  --repo-password   Password for private repository authentication
  --name           Custom name for the new extension (overrides original)
  --label          Custom label for the new extension (overrides original)

Flag dependencies:
  - If accessing a private repository, both --repo-username and --repo-password
    are required together

Examples:
  # Clone extension from default public repository
  metalcloud extension create-from-repo workflows/deployment/basic-deployment
  
  # Clone with custom name and label
  metalcloud extension create-from-repo workflows/cleanup/resource-cleanup \
    --name "My Resource Cleanup" --label "my-resource-cleanup"
  
  # Clone from private repository
  metalcloud extension create-from-repo actions/monitoring/health-check \
    --repo-url https://private.com/extensions \
    --repo-username user --repo-password pass \
    --name "Custom Health Check"`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionCreateFromRepo(
				cmd.Context(),
				args[0],
				extensionFlags.repoUrl,
				extensionFlags.repoUsername,
				extensionFlags.repoPassword,
				extensionFlags.name,
				extensionFlags.label,
			)
		},
	}

	extensionPublishCmd = &cobra.Command{
		Use:        "publish extension_id_or_label",
		Short:      "Activate a draft or suspended extension (deprecated, use activate)",
		Deprecated: `use "extension activate" instead.`,
		Long: `Activate a draft or suspended extension, making it available for use across the platform.

DEPRECATED: The platform API deprecated its publish action in favor of the activate
action, which performs the same transition. This command is kept for backwards
compatibility, now runs the activate action, and will be removed in a future release.
Use "extension activate" instead.

Arguments:
  extension_id_or_label    The unique ID or label of the extension to activate

Requirements:
- Extension must be in draft or suspended status
- User must have write permissions for extensions

Examples:
  # Preferred - activate extension by ID
  metalcloud extension activate 12345

  # Deprecated equivalent
  metalcloud extension publish 12345`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionPublish(cmd.Context(), args[0])
		},
	}

	extensionArchiveCmd = &cobra.Command{
		Use:   "archive extension_id_or_label",
		Short: "Deactivate an active extension and make it unavailable",
		Long: `Deactivate an active extension making it unavailable for use across the platform.

This command archives an active extension, changing its status from active to archived.
Archived extensions are no longer available for use in workflows, applications, and
actions, but their definitions and history are preserved.

Archiving is useful when you want to retire an extension without permanently deleting
it. Archived extensions can be viewed but cannot be used or modified. To reactivate
an archived extension, you must create a new version.

Arguments:
  extension_id_or_label    The unique ID or label of the active extension to archive

Requirements:
- Extension must be in active status
- User must have write permissions for extensions
- Extension should not be actively used in critical workflows

Examples:
  # Archive extension by ID
  metalcloud extension archive 12345
  
  # Archive extension by label
  metalcloud extension archive deprecated-workflow-v1`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionArchive(cmd.Context(), args[0])
		},
	}

	extensionDeleteCmd = &cobra.Command{
		Use:     "delete extension_id_or_label",
		Aliases: []string{"rm"},
		Short:   "Permanently delete an extension",
		Long: `Permanently delete an extension from the platform.

This command permanently removes an extension identified by its ID or label.
Unlike archiving, which preserves the extension's definition and history in an
inactive state, deletion is irreversible and removes the extension entirely.

Arguments:
  extension_id_or_label    The unique ID or label of the extension to delete

Requirements:
- Extension must exist and be accessible
- User must have write permissions for extensions
- Extension should not be in use by any active extension instances

Examples:
  # Delete extension by ID
  metalcloud extension delete 12345

  # Delete extension by label
  metalcloud extension rm deprecated-workflow-v1`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionDelete(cmd.Context(), args[0])
		},
	}

	extensionActivateCmd = &cobra.Command{
		Use:   "activate extension_id_or_label",
		Short: "Activate a draft or suspended extension",
		Long: `Activate an extension, making it available for use across the platform.

This command transitions an extension from draft or suspended status to active status.
Use it both to activate a newly created draft extension and to re-enable an extension
that was previously suspended. Only active extensions are available for use in
workflows, applications, and actions.

This command replaces the deprecated 'publish' command.

Arguments:
  extension_id_or_label    The unique ID or label of the extension to activate

Requirements:
- Extension must be in draft or suspended status
- User must have write permissions for extensions

Examples:
  # Activate extension by ID
  metalcloud extension activate 12345

  # Activate extension by label
  metalcloud extension activate my-workflow-v1`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionActivate(cmd.Context(), args[0])
		},
	}

	extensionSuspendCmd = &cobra.Command{
		Use:   "suspend extension_id_or_label",
		Short: "Suspend an active extension",
		Long: `Suspend an extension, temporarily disabling it without archiving or deleting it.

This command transitions an active extension to the suspended status. Suspended
extensions are unavailable for use but can be reactivated later with the activate
command.

Arguments:
  extension_id_or_label    The unique ID or label of the extension to suspend

Examples:
  # Suspend extension by ID
  metalcloud extension suspend 12345

  # Suspend extension by label
  metalcloud extension suspend my-workflow-v1`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionSuspend(cmd.Context(), args[0])
		},
	}

	extensionSiteConfigCmd = &cobra.Command{
		Use:     "site-config [command]",
		Aliases: []string{"site-configs"},
		Short:   "Manage per-site configuration for extensions",
		Long: `Manage per-site configuration variables for extensions.

Site configurations bind an extension to a specific site with a set of configuration
variables, controlling how the extension behaves on that site.

Available Commands:
  list             List the site configurations for an extension
  get              Get the configuration values for an extension on a site
  credentials      Get the credentials stored with an extension's site configuration
  set              Set the configuration values for an extension on a site
  delete           Remove an extension's configuration for a site
  list-for-site    List the extension configurations defined for a site`,
	}

	extensionSiteConfigListCmd = &cobra.Command{
		Use:     "list extension_id_or_label",
		Aliases: []string{"ls"},
		Short:   "List the site configurations for an extension",
		Long: `List all per-site configurations defined for an extension.

Arguments:
  extension_id_or_label    The unique ID or label of the extension

Examples:
  metalcloud extension site-config list 12345
  metalcloud extension site-config list my-workflow-v1`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_READ},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionSiteConfigList(cmd.Context(), args[0])
		},
	}

	extensionSiteConfigGetCmd = &cobra.Command{
		Use:     "get extension_id_or_label site_id_or_label",
		Aliases: []string{"show"},
		Short:   "Get the configuration values for an extension on a site",
		Long: `Get the configuration variable values for an extension on a specific site.

Arguments:
  extension_id_or_label    The unique ID or label of the extension
  site_id_or_label         The unique ID or label of the site

Examples:
  metalcloud extension site-config get 12345 1
  metalcloud extension site-config get my-workflow-v1 my-site`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_READ},
		Args:         cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionSiteConfigGet(cmd.Context(), args[0], args[1])
		},
	}

	extensionSiteConfigCredentialsCmd = &cobra.Command{
		Use:     "credentials extension_id_or_label site_id_or_label",
		Aliases: []string{"creds", "get-credentials"},
		Short:   "Get the credentials stored with an extension's site configuration",
		Long: `Get the credentials of the configuration an extension has on a specific site.

The returned object is free-form: its keys depend on what the extension stores.

Arguments:
  extension_id_or_label    The unique ID or label of the extension
  site_id_or_label         The unique ID or label of the site

Examples:
  metalcloud extension site-config credentials 12345 1
  metalcloud extension site-config creds my-workflow-v1 my-site -f json`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_READ},
		Args:         cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionSiteConfigCredentials(cmd.Context(), args[0], args[1])
		},
	}

	extensionSiteConfigSetCmd = &cobra.Command{
		Use:     "set extension_id_or_label site_id_or_label",
		Aliases: []string{"update", "edit"},
		Short:   "Set the configuration values for an extension on a site",
		Long: `Set the configuration variable values for an extension on a specific site.

The configuration values must be provided through the --config-source flag, which
accepts either 'pipe' for stdin input or a path to a JSON file.

Arguments:
  extension_id_or_label    The unique ID or label of the extension
  site_id_or_label         The unique ID or label of the site

Required Flags:
  --config-source string   Source of the configuration values (pipe or JSON file path)

JSON Configuration Format:
  [
    {"label": "variable1", "value": "value1"},
    {"label": "variable2", "value": true}
  ]

Examples:
  # Set from JSON file
  metalcloud extension site-config set 12345 1 --config-source ./config.json

  # Set from pipe
  echo '[{"label":"env","value":"prod"}]' | metalcloud extension site-config set my-workflow-v1 my-site --config-source pipe`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			config, err := utils.ReadConfigFromPipeOrFile(extensionFlags.configSource)
			if err != nil {
				return err
			}
			return extension.ExtensionSiteConfigSet(cmd.Context(), args[0], args[1], config)
		},
	}

	extensionSiteConfigDeleteCmd = &cobra.Command{
		Use:     "delete extension_id_or_label site_id_or_label",
		Aliases: []string{"rm"},
		Short:   "Remove an extension's configuration for a site",
		Long: `Remove the per-site configuration of an extension for a specific site.

Arguments:
  extension_id_or_label    The unique ID or label of the extension
  site_id_or_label         The unique ID or label of the site

Examples:
  metalcloud extension site-config delete 12345 1
  metalcloud extension site-config rm my-workflow-v1 my-site`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_WRITE},
		Args:         cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.ExtensionSiteConfigDelete(cmd.Context(), args[0], args[1])
		},
	}

	extensionSiteConfigListForSiteCmd = &cobra.Command{
		Use:   "list-for-site site_id_or_label",
		Short: "List the extension configurations defined for a site",
		Long: `List all extension configurations defined for a specific site.

Arguments:
  site_id_or_label    The unique ID or label of the site

Examples:
  metalcloud extension site-config list-for-site 1
  metalcloud extension site-config list-for-site my-site`,
		SilenceUsage: true,
		Annotations:  map[string]string{system.REQUIRED_PERMISSION: system.PERMISSION_EXTENSIONS_READ},
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return extension.SiteExtensionConfigList(cmd.Context(), args[0])
		},
	}
)

func init() {
	rootCmd.AddCommand(extensionCmd)

	extensionCmd.AddCommand(extensionListCmd)
	extensionListCmd.Flags().StringSliceVar(&extensionFlags.filterLabel, "filter-label", nil, "Filter extensions by label")
	extensionListCmd.Flags().StringSliceVar(&extensionFlags.filterName, "filter-name", nil, "Filter extensions by name")
	extensionListCmd.Flags().StringSliceVar(&extensionFlags.filterStatus, "filter-status", nil, "Filter extensions by status (draft, active, archived)")
	extensionListCmd.Flags().StringSliceVar(&extensionFlags.filterKind, "filter-kind", nil, "Filter extensions by kind (application, workflow, action)")
	// extensionListCmd.Flags().StringVar(&extensionFlags.filterPublic, "filter-public", "", "Filter extensions by public status (true/false)")

	extensionCmd.AddCommand(extensionGetCmd)

	extensionCmd.AddCommand(extensionCreateCmd)
	extensionCreateCmd.Flags().StringVar(&extensionFlags.definitionSource, "definition-source", "", "Source of the extension definition. Can be 'pipe' or path to a JSON file.")
	extensionCreateCmd.MarkFlagRequired("definition-source") // #nosec G104 -- flag is defined above; only fails for unknown flag names

	extensionCmd.AddCommand(extensionUpdateCmd)
	extensionUpdateCmd.Flags().StringVar(&extensionFlags.definitionSource, "definition-source", "", "Source of the updated extension definition. Can be 'pipe' or path to a JSON file.")

	extensionCmd.AddCommand(extensionListRepoCmd)
	extensionListRepoCmd.Flags().StringVar(&extensionFlags.repoUrl, "repo-url", "", "Private repo to use.")
	extensionListRepoCmd.Flags().StringVar(&extensionFlags.repoUsername, "repo-username", "", "Private repo username.")
	extensionListRepoCmd.Flags().StringVar(&extensionFlags.repoPassword, "repo-password", "", "Private repo password.")
	extensionListRepoCmd.MarkFlagsRequiredTogether("repo-username", "repo-password")

	extensionCmd.AddCommand(extensionCreateFromRepoCmd)
	extensionCreateFromRepoCmd.Flags().StringVar(&extensionFlags.repoUrl, "repo-url", "", "Private repo to use.")
	extensionCreateFromRepoCmd.Flags().StringVar(&extensionFlags.repoUsername, "repo-username", "", "Private repo username.")
	extensionCreateFromRepoCmd.Flags().StringVar(&extensionFlags.repoPassword, "repo-password", "", "Private repo password.")
	extensionCreateFromRepoCmd.Flags().StringVar(&extensionFlags.name, "name", "", "Name of the extension.")
	extensionCreateFromRepoCmd.Flags().StringVar(&extensionFlags.label, "label", "", "Label of the extension.")
	extensionCreateFromRepoCmd.MarkFlagsRequiredTogether("repo-username", "repo-password")

	extensionCmd.AddCommand(extensionPublishCmd)
	extensionCmd.AddCommand(extensionArchiveCmd)
	extensionCmd.AddCommand(extensionDeleteCmd)
	extensionCmd.AddCommand(extensionActivateCmd)
	extensionCmd.AddCommand(extensionSuspendCmd)

	extensionCmd.AddCommand(extensionSiteConfigCmd)
	extensionSiteConfigCmd.AddCommand(extensionSiteConfigListCmd)
	extensionSiteConfigCmd.AddCommand(extensionSiteConfigGetCmd)
	extensionSiteConfigCmd.AddCommand(extensionSiteConfigCredentialsCmd)

	extensionSiteConfigCmd.AddCommand(extensionSiteConfigSetCmd)
	extensionSiteConfigSetCmd.Flags().StringVar(&extensionFlags.configSource, "config-source", "", "Source of the site configuration values. Can be 'pipe' or path to a JSON file.")
	extensionSiteConfigSetCmd.MarkFlagRequired("config-source") // #nosec G104 -- flag is defined above; only fails for unknown flag names

	extensionSiteConfigCmd.AddCommand(extensionSiteConfigDeleteCmd)
	extensionSiteConfigCmd.AddCommand(extensionSiteConfigListForSiteCmd)
}
