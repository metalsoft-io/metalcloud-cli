package fabric

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/metalsoft-io/metalcloud-cli/pkg/api"
	"github.com/metalsoft-io/metalcloud-cli/pkg/formatter"
	"github.com/metalsoft-io/metalcloud-cli/pkg/logger"
	"github.com/metalsoft-io/metalcloud-cli/pkg/response_inspector"
	"github.com/metalsoft-io/metalcloud-cli/pkg/utils"
	sdk "github.com/metalsoft-io/metalcloud-sdk-go"
)

var (
	ValidBgpSessionNumberings         = []string{"inherited", "numbered", "unnumbered"}
	ValidBgpSessionLinkConfigurations = []string{"disabled", "active", "passive"}
)

const (
	DefaultBgpSessionBulkConcurrency = 10
	statusDeleted                    = "deleted"

	skipReasonHasSession     = "already have a BGP session"
	skipReasonDeleted        = "are being deleted"
	skipReasonExternalSystem = "go to an external system"
	skipReasonInAggregation  = "are part of a link aggregation"
)

type BgpSessionBulkOptions struct {
	LinkIds              []string
	AllLinks             bool
	BgpNumbering         string
	BgpLinkConfiguration string
	CustomVariables      []string
	Concurrency          int
	DryRun               bool
}

type plannedBgpSession struct {
	LinkId               int64  `json:"linkId" yaml:"linkId"`
	BgpNumbering         string `json:"bgpNumbering" yaml:"bgpNumbering"`
	BgpLinkConfiguration string `json:"bgpLinkConfiguration" yaml:"bgpLinkConfiguration"`
}

var plannedBgpSessionPrintConfig = formatter.PrintConfig{
	FieldsConfig: map[string]formatter.RecordFieldConfig{
		"LinkId":               {Title: "Link", Order: 1},
		"BgpNumbering":         {Title: "Numbering", Order: 2},
		"BgpLinkConfiguration": {Title: "Link Config", Order: 3},
	},
}

// BgpSessionCreateBulk creates one BGP session per link, sending several requests at a time.
// Links that already have a session are skipped, so running it again only fills in what is missing.
func BgpSessionCreateBulk(ctx context.Context, fabricIdOrLabel string, opts BgpSessionBulkOptions) error {
	customVariables, err := validateBgpSessionBulkOptions(opts)
	if err != nil {
		return err
	}

	fabricInfo, err := GetFabricByIdOrLabel(ctx, fabricIdOrLabel)
	if err != nil {
		return err
	}
	fabricId, err := utils.GetInt64FromString(fabricInfo.Id)
	if err != nil {
		return err
	}
	if fabricInfo.DeployId != nil && *fabricInfo.DeployId != 0 {
		return fmt.Errorf("fabric '%s' has a deploy in progress (deploy ID %d); wait until it finishes", fabricIdOrLabel, *fabricInfo.DeployId)
	}

	client := api.GetApiClient(ctx)

	links, _, err := utils.FetchAllPages(client.NetworkFabricAPI.GetNetworkFabricLinks(ctx, fabricId))
	if err != nil {
		return err
	}
	sessions, _, err := utils.FetchAllPages(client.NetworkFabricAPI.GetNetworkFabricBgpSessions(ctx, fabricId))
	if err != nil {
		return err
	}

	linkIds, skipped, err := selectBgpSessionLinks(links, linksWithBgpSession(sessions), opts, fabricIdOrLabel)
	if err != nil {
		return err
	}

	if opts.DryRun {
		planned := make([]plannedBgpSession, 0, len(linkIds))
		for _, linkId := range linkIds {
			planned = append(planned, plannedBgpSession{linkId, opts.BgpNumbering, opts.BgpLinkConfiguration})
		}
		if len(planned) > 0 {
			if err := formatter.PrintResult(planned, &plannedBgpSessionPrintConfig); err != nil {
				return err
			}
		}
		printBgpSessionBulkSummary("Would create", len(linkIds), 0, skipped)
		return nil
	}

	created, failures := createBgpSessions(ctx, client, fabricId, linkIds, opts, customVariables)

	if len(created) > 0 {
		if err := formatter.PrintResult(created, &bgpSessionPrintConfig); err != nil {
			failures = append(failures, err)
		}
	}
	printBgpSessionBulkSummary("Created", len(created), len(failures), skipped)

	if len(failures) > 0 {
		lines := make([]string, 0, len(failures))
		for _, failure := range failures {
			lines = append(lines, "  - "+failure.Error())
		}
		return fmt.Errorf("bulk BGP session creation completed with %d error(s):\n%s", len(failures), strings.Join(lines, "\n"))
	}
	return nil
}

func validateBgpSessionBulkOptions(opts BgpSessionBulkOptions) (map[string]interface{}, error) {
	if len(opts.LinkIds) > 0 && opts.AllLinks {
		return nil, fmt.Errorf("give either link IDs or --all, not both")
	}
	if len(opts.LinkIds) == 0 && !opts.AllLinks {
		return nil, fmt.Errorf("give the link IDs to configure, or --all for every switch-to-switch link of the fabric")
	}
	if !slices.Contains(ValidBgpSessionNumberings, opts.BgpNumbering) {
		return nil, fmt.Errorf("invalid BGP numbering '%s'; valid values are: %s",
			opts.BgpNumbering, strings.Join(ValidBgpSessionNumberings, ", "))
	}
	if !slices.Contains(ValidBgpSessionLinkConfigurations, opts.BgpLinkConfiguration) {
		return nil, fmt.Errorf("invalid BGP link configuration '%s'; valid values are: %s",
			opts.BgpLinkConfiguration, strings.Join(ValidBgpSessionLinkConfigurations, ", "))
	}
	if opts.Concurrency < 1 {
		return nil, fmt.Errorf("concurrency must be at least 1, got %d", opts.Concurrency)
	}

	if len(opts.CustomVariables) == 0 {
		return nil, nil
	}
	customVariables := map[string]interface{}{}
	for _, cv := range opts.CustomVariables {
		key, value, found := strings.Cut(cv, "=")
		if !found || key == "" {
			return nil, fmt.Errorf("invalid custom variable format '%s' - expected key=value", cv)
		}
		customVariables[key] = value
	}
	return customVariables, nil
}

func linksWithBgpSession(sessions []sdk.NetworkFabricBGPSession) map[int64]bool {
	result := map[int64]bool{}
	for _, session := range sessions {
		if session.Status == statusDeleted {
			continue
		}
		if session.NetworkFabricLinkId != nil {
			result[*session.NetworkFabricLinkId] = true
		} else if session.NetworkFabricLink != nil {
			result[session.NetworkFabricLink.Id] = true
		}
	}
	return result
}

// selectBgpSessionLinks picks the links to create sessions on. With --all it keeps only
// switch-to-switch links that are not part of a link aggregation (the underlay links).
func selectBgpSessionLinks(links []sdk.NetworkFabricLink, hasSession map[int64]bool, opts BgpSessionBulkOptions, fabricIdOrLabel string) ([]int64, map[string]int, error) {
	skipped := map[string]int{}
	candidates := []sdk.NetworkFabricLink{}

	if opts.AllLinks {
		for _, link := range links {
			switch {
			case link.ExternalSystemId != nil:
				skipped[skipReasonExternalSystem]++
			case link.NetworkFabricLinkAggregationId != nil || link.LinkAggregation != nil:
				skipped[skipReasonInAggregation]++
			default:
				candidates = append(candidates, link)
			}
		}
	} else {
		linksById := make(map[int64]sdk.NetworkFabricLink, len(links))
		for _, link := range links {
			linksById[link.Id] = link
		}
		seen := map[int64]bool{}
		for _, ref := range opts.LinkIds {
			linkId, err := utils.GetInt64FromString(ref)
			if err != nil {
				return nil, nil, fmt.Errorf("invalid fabric link ID: '%s'", ref)
			}
			link, found := linksById[linkId]
			if !found {
				return nil, nil, fmt.Errorf("link %d not found in fabric '%s'", linkId, fabricIdOrLabel)
			}
			if !seen[linkId] {
				seen[linkId] = true
				candidates = append(candidates, link)
			}
		}
	}

	linkIds := make([]int64, 0, len(candidates))
	for _, link := range candidates {
		switch {
		case link.Status == statusDeleted:
			skipped[skipReasonDeleted]++
		case hasSession[link.Id]:
			skipped[skipReasonHasSession]++
		default:
			linkIds = append(linkIds, link.Id)
		}
	}
	slices.Sort(linkIds)

	return linkIds, skipped, nil
}

func createBgpSessions(ctx context.Context, client *sdk.APIClient, fabricId int64, linkIds []int64, opts BgpSessionBulkOptions, customVariables map[string]interface{}) ([]sdk.NetworkFabricBGPSession, []error) {
	results := make([]*sdk.NetworkFabricBGPSession, len(linkIds))
	errs := make([]error, len(linkIds))

	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(opts.Concurrency, len(linkIds)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				linkId := linkIds[index]
				session, httpRes, err := client.NetworkFabricAPI.
					CreateNetworkFabricBgpSession(ctx, fabricId).
					CreateNetworkFabricBGPSession(sdk.CreateNetworkFabricBGPSession{
						BgpNumbering:         opts.BgpNumbering,
						BgpLinkConfiguration: opts.BgpLinkConfiguration,
						CustomVariables:      maps.Clone(customVariables),
						LinkId:               sdk.PtrInt64(linkId),
					}).
					Execute()
				if err := response_inspector.InspectResponse(httpRes, err); err != nil {
					errs[index] = fmt.Errorf("link %d: %w", linkId, err)
					continue
				}
				logger.Get().Info().Msgf("Created BGP session %d on link %d", session.Id, linkId)
				results[index] = session
			}
		}()
	}
	for index := range linkIds {
		jobs <- index
	}
	close(jobs)
	wg.Wait()

	created := make([]sdk.NetworkFabricBGPSession, 0, len(linkIds))
	failures := make([]error, 0)
	for index := range linkIds {
		if errs[index] != nil {
			failures = append(failures, errs[index])
		} else if results[index] != nil {
			created = append(created, *results[index])
		}
	}
	return created, failures
}

func printBgpSessionBulkSummary(verb string, done int, failed int, skipped map[string]int) {
	fmt.Fprintf(os.Stderr, "%s %d BGP session(s)", verb, done)
	if failed > 0 {
		fmt.Fprintf(os.Stderr, ", %d failed", failed)
	}
	fmt.Fprintln(os.Stderr)
	for _, reason := range []string{skipReasonHasSession, skipReasonDeleted, skipReasonExternalSystem, skipReasonInAggregation} {
		if skipped[reason] > 0 {
			fmt.Fprintf(os.Stderr, "Skipped %d link(s) that %s\n", skipped[reason], reason)
		}
	}
}
