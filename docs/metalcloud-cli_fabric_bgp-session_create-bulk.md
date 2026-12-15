## metalcloud-cli fabric bgp-session create-bulk

Create BGP sessions on many fabric links at once

### Synopsis

Create a BGP session (the underlay BGP configuration of a link) on many links of
a network fabric with one command, instead of one 'bgp-session create' per link.

Pick the links either by ID or with --all. --all takes every switch-to-switch
link of the fabric; it leaves out links to external systems and links that are
part of a link aggregation (create those with 'bgp-session create' and a
linkAggregationId). Links that already have a BGP session and links being
deleted are skipped, so running the command again only fills in what is missing.

Every session gets the same numbering, link configuration and custom variables.
The sessions are created as draft; run 'fabric deploy' to push them to the switches.

Arguments:
  fabric_id     The ID or name of the fabric
  link_id...    IDs of the links to configure (see 'fabric get-links'); not used with --all

Flags:
  --all                         Configure every switch-to-switch link of the fabric
  --bgp-numbering               inherited, numbered or unnumbered (default inherited)
  --bgp-link-configuration      disabled, active or passive (default active)
  --custom-variable key=value   Custom variable set on every session; repeat for more
  --concurrency                 How many sessions are created at the same time (default 10)
  --dry-run                     List the links that would get a session, without creating anything

Examples:
  # Preview the underlay BGP sessions for every switch-to-switch link
  metalcloud-cli fabric bgp-session create-bulk my-fabric --all --dry-run

  # Configure every switch-to-switch link as unnumbered, active BGP
  metalcloud-cli fabric bgp-session create-bulk my-fabric --all --bgp-numbering unnumbered

  # Configure only some links
  metalcloud-cli fabric bgp-session create-bulk 12345 101 102 103 --bgp-link-configuration passive

```
metalcloud-cli fabric bgp-session create-bulk fabric_id [link_id...] [flags]
```

### Options

```
      --all[=true|false]                Configure every switch-to-switch link of the fabric.
      --bgp-link-configuration string   BGP link configuration: disabled, active or passive. (default "active")
      --bgp-numbering string            BGP numbering: inherited, numbered or unnumbered. (default "inherited")
      --concurrency int                 How many sessions are created at the same time. (default 10)
      --custom-variable stringArray     Custom variable (key=value) set on every session. Repeat for more.
      --dry-run[=true|false]            List the links that would get a session, without creating anything.
  -h, --help[=true|false]               help for create-bulk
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

* [metalcloud-cli fabric bgp-session](metalcloud-cli_fabric_bgp-session.md)	 - Manage the BGP sessions of a fabric

