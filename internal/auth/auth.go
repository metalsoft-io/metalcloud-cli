package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/metalsoft-io/metalcloud-cli/pkg/api"
	"github.com/metalsoft-io/metalcloud-cli/pkg/formatter"
	"github.com/metalsoft-io/metalcloud-cli/pkg/logger"
	"github.com/metalsoft-io/metalcloud-cli/pkg/response_inspector"
	sdk "github.com/metalsoft-io/metalcloud-sdk-go"
)

type AuthLdapGroupMapping struct {
	GroupName string `json:"groupName"`
	RoleName  string `json:"roleName"`
	Priority  int32  `json:"priority"`
}

type AuthLdapMappingOptions struct {
	SourceID string
	RoleName string
	Priority int32
}

// AuthLdapMappingUpdateOptions leaves a mapping's role or priority unchanged when RoleName is empty or Priority is nil.
type AuthLdapMappingUpdateOptions struct {
	SourceID string
	RoleName string
	Priority *int32
}

var authLdapMappingPrintConfig = formatter.PrintConfig{
	FieldsConfig: map[string]formatter.RecordFieldConfig{
		"GroupName": {
			Title: "Group",
			Order: 1,
		},
		"RoleName": {
			Title:    "Role",
			MaxWidth: 30,
			Order:    2,
		},
		"Priority": {
			Title: "Priority",
			Order: 3,
		},
	},
}

func AuthLdapMappingList(ctx context.Context, sourceID string) error {
	logger.Get().Info().Msgf("Listing all LDAP mappings")

	authConfig, err := getAuthConfig(ctx)
	if err != nil {
		return err
	}

	source, err := getLdapSource(authConfig, sourceID)
	if err != nil {
		return err
	}

	mappings := getLdapGroupMapping(source)

	return formatter.PrintResult(mappings, &authLdapMappingPrintConfig)
}

func AuthLdapMappingAdd(ctx context.Context, groupName string, opts AuthLdapMappingOptions) error {
	logger.Get().Info().Msgf("Adding LDAP mapping for group '%s'", groupName)

	return editLdapSource(ctx, opts.SourceID, func(source map[string]interface{}) error {
		if source["groupsMapping"] == nil {
			source["groupsMapping"] = []interface{}{}
		}

		for _, mapping := range source["groupsMapping"].([]interface{}) {
			if mapping.(map[string]interface{})["groupName"] == groupName {
				return fmt.Errorf("mapping for LDAP group '%s' already exists", groupName)
			}
		}

		newMapping := map[string]interface{}{
			"groupName": groupName,
			"roleName":  opts.RoleName,
			"priority":  float64(opts.Priority),
		}

		source["groupsMapping"] = append(source["groupsMapping"].([]interface{}), newMapping)
		return nil
	})
}

func AuthLdapMappingUpdate(ctx context.Context, groupName string, opts AuthLdapMappingUpdateOptions) error {
	logger.Get().Info().Msgf("Updating LDAP mapping for group '%s'", groupName)

	return editLdapSource(ctx, opts.SourceID, func(source map[string]interface{}) error {
		if source["groupsMapping"] == nil {
			return fmt.Errorf("no LDAP group mapping found")
		}

		matchFound := false
		for _, mapping := range source["groupsMapping"].([]interface{}) {
			m := mapping.(map[string]interface{})
			if m["groupName"] == groupName {
				if opts.RoleName != "" {
					m["roleName"] = opts.RoleName
				}
				if opts.Priority != nil {
					m["priority"] = float64(*opts.Priority)
				}
				matchFound = true
				break
			}
		}

		if !matchFound {
			return fmt.Errorf("no mapping found for LDAP group '%s'", groupName)
		}
		return nil
	})
}

func AuthLdapMappingRemove(ctx context.Context, groupName string, sourceID string) error {
	logger.Get().Info().Msgf("Removing LDAP mapping for group '%s'", groupName)

	return editLdapSource(ctx, sourceID, func(source map[string]interface{}) error {
		if source["groupsMapping"] == nil {
			return fmt.Errorf("no LDAP group mapping found")
		}

		matchFound := false
		newGroupsMapping := []interface{}{}
		for _, mapping := range source["groupsMapping"].([]interface{}) {
			if mapping.(map[string]interface{})["groupName"] == groupName {
				matchFound = true
			} else {
				newGroupsMapping = append(newGroupsMapping, mapping)
			}
		}

		if !matchFound {
			return fmt.Errorf("no mapping found for LDAP group '%s'", groupName)
		}

		source["groupsMapping"] = newGroupsMapping
		return nil
	})
}

// editLdapSource applies edit to the selected LDAP source and sends the whole ldap
// list back with every other source unchanged (an older server's single ldap object
// is sent back as that object). The backend keeps each source's bind credentials by
// source id when they are omitted.
func editLdapSource(ctx context.Context, sourceID string, edit func(source map[string]interface{}) error) error {
	authConfig, err := getAuthConfig(ctx)
	if err != nil {
		return err
	}

	source, err := getLdapSource(authConfig, sourceID)
	if err != nil {
		return err
	}

	if err := edit(source); err != nil {
		return err
	}

	// source is an element of authConfig["ldap"], edited in place.
	authConfig, err = patchAuthConfig(ctx, map[string]interface{}{"ldap": authConfig["ldap"]})
	if err != nil {
		return err
	}

	updated, err := getLdapSource(authConfig, stringValue(source["id"]))
	if err != nil {
		return err
	}

	return formatter.PrintResult(getLdapGroupMapping(updated), &authLdapMappingPrintConfig)
}

// The v7.4 SDK models the LDAP mapping fields (groupName/roleName/priority and the
// profileMapping attributes) as map[string]interface{}, which cannot represent the
// API's scalar values — so typed (un)marshalling of the auth configuration fails on
// valid responses. We read and write the auth config as raw JSON to work around it.

func getAuthConfig(ctx context.Context) (map[string]interface{}, error) {
	httpRes, reqErr := authConfigRequest(ctx, http.MethodGet, "/api/v2/config?filter=auth", nil)
	config, err := parseAuthConfigResponse(httpRes, reqErr)
	if err != nil {
		return nil, err
	}

	if config == nil {
		logger.Get().Warn().Msg("No auth configuration found")
		return nil, nil
	}

	authConfig, ok := config["auth"].(map[string]interface{})
	if !ok || authConfig == nil {
		logger.Get().Warn().Msg("No auth configuration found")
		return nil, nil
	}

	return authConfig, nil
}

func patchAuthConfig(ctx context.Context, authConfigChange map[string]interface{}) (map[string]interface{}, error) {
	httpRes, reqErr := authConfigRequest(ctx, http.MethodPut, "/api/v2/config/auth", authConfigChange)
	return parseAuthConfigResponse(httpRes, reqErr)
}

// authConfigRequest performs a direct HTTP request against the configuration API,
// bypassing the SDK's typed configuration models (see note above).
func authConfigRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	client := api.GetApiClient(ctx)
	cfg := client.GetConfig()

	baseURL, err := cfg.ServerURL(0, nil)
	if err != nil {
		return nil, err
	}

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth, ok := ctx.Value(sdk.ContextAccessToken).(string); ok {
		req.Header.Set("Authorization", "Bearer "+auth)
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return resp, err
	}

	// Re-wrap the body so response_inspector can read it for error formatting.
	respBody, readErr := io.ReadAll(resp.Body)
	resp.Body.Close() // #nosec G104 -- closing a fully read response body
	resp.Body = io.NopCloser(bytes.NewBuffer(respBody))
	if readErr != nil {
		return resp, readErr
	}

	return resp, nil
}

// parseAuthConfigResponse inspects the HTTP response for errors and parses its body
// into a generic map without SDK type unmarshalling.
func parseAuthConfigResponse(httpRes *http.Response, reqErr error) (map[string]interface{}, error) {
	if err := response_inspector.InspectResponse(httpRes, reqErr); err != nil {
		return nil, err
	}
	if httpRes == nil {
		return nil, fmt.Errorf("no response from server")
	}

	body, err := io.ReadAll(httpRes.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if len(body) == 0 {
		return nil, nil
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse auth configuration: %w", err)
	}

	return result, nil
}

// getLdapSource returns the LDAP source with the given id. An empty sourceID selects
// the only source, and is an error when there are several. The returned map is an
// element of authConfig["ldap"], so edits to it show in authConfig.
func getLdapSource(authConfig map[string]interface{}, sourceID string) (map[string]interface{}, error) {
	// A server from before multiple LDAP sources sends its one LDAP configuration as an object, without an id.
	if block, ok := authConfig["ldap"].(map[string]interface{}); ok {
		if sourceID != "" {
			return nil, fmt.Errorf("this server has a single LDAP configuration, leave out --source")
		}
		return block, nil
	}

	list, _ := authConfig["ldap"].([]interface{})
	if len(list) == 0 {
		return nil, fmt.Errorf("no LDAP sources configured")
	}

	sources := []map[string]interface{}{}
	ids := []string{}
	for _, item := range list {
		source, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		sources = append(sources, source)
		ids = append(ids, stringValue(source["id"]))
	}

	if sourceID == "" {
		if len(sources) == 1 {
			return sources[0], nil
		}
		return nil, fmt.Errorf("several LDAP sources exist, pass --source with one of: %s", strings.Join(ids, ", "))
	}

	for i, source := range sources {
		if ids[i] == sourceID {
			return source, nil
		}
	}

	return nil, fmt.Errorf("LDAP source %q not found", sourceID)
}

func getLdapGroupMapping(ldapConfig map[string]interface{}) []AuthLdapGroupMapping {
	groupsMapping, ok := ldapConfig["groupsMapping"]
	if !ok || groupsMapping == nil {
		logger.Get().Warn().Msg("No LDAP group mappings found")
		return nil
	}

	mappings := []AuthLdapGroupMapping{}
	for _, mapping := range groupsMapping.([]interface{}) {
		m := mapping.(map[string]interface{})
		groupMapping := AuthLdapGroupMapping{
			GroupName: m["groupName"].(string),
			RoleName:  m["roleName"].(string),
			Priority:  int32(m["priority"].(float64)),
		}
		mappings = append(mappings, groupMapping)
	}

	return mappings
}

func stringValue(v interface{}) string {
	if v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}
