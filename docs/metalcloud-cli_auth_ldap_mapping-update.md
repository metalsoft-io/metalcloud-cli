## metalcloud-cli auth ldap mapping-update

Update LDAP group mapping

### Synopsis

Update an existing LDAP group-to-role mapping.

This command modifies an existing mapping between an LDAP group and a MetalCloud role.
You can update the role name, the priority, or any of the optional attributes. At
least one of these flags must be provided.

Passing one of the optional string flags (--user-external-identifier, --username,
--email) with an empty value resets the attribute to its default (objectGUID,
sAMAccountName, mail respectively).

The priority value determines which role is assigned when a user belongs to multiple
LDAP groups with different mappings. Lower priority numbers take precedence over
higher ones.

Examples:
  # Update the role name for "Power Users" group
  metalcloud-cli auth ldap mapping-update "Power Users" --role-name senior-developer

  # Update the priority for "Developers" group
  metalcloud-cli auth ldap mapping-update "Developers" --priority 15

  # Update both role name and priority
  metalcloud-cli auth ldap mapping-update "Guests" --role-name read-only --priority 20

  # Reset the email attribute to its default value
  metalcloud-cli auth ldap mapping-update "Developers" --email ""

```
metalcloud-cli auth ldap mapping-update group_name [flags]
```

### Options

```
      --email string                      LDAP attribute used as the email.
  -h, --help[=true|false]                 help for mapping-update
      --priority int32                    Mapping priority. (default 10)
      --role-name string                  Role name to map to the LDAP group.
      --user-external-identifier string   LDAP attribute used as the user external identifier.
      --username string                   LDAP attribute used as the username.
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

* [metalcloud-cli auth ldap](metalcloud-cli_auth_ldap.md)	 - Manage LDAP authentication settings

