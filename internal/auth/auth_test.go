package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/metalsoft-io/metalcloud-cli/internal/testutils"
)

func TestMain(m *testing.M) {
	testutils.SetupTestFormat()
	m.Run()
}

// authConfigWithMappings returns a minimal /api/v2/configuration response that
// contains an LDAP group mapping so AuthLdapMappingList has data to print.
func authConfigWithMappings() map[string]any {
	return map[string]any{
		"auth": map[string]any{
			"ldap": []any{map[string]any{
				"groupsMapping": []any{
					map[string]any{
						"groupName":      "cn=admins,dc=example,dc=com",
						"roleName":       "admin",
						"priority":       float64(1),
						"quotaProfileId": "default",
					},
				},
			}},
		},
	}
}

func TestAuthLdapMappingList_HappyPath(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, authConfigWithMappings()),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	if err := AuthLdapMappingList(ctx, ""); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
}

func TestAuthLdapMappingList_500(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.ErrorHandler(500, "internal server error"),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	if err := AuthLdapMappingList(ctx, ""); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestAuthLdapMappingList_EmptyMappings(t *testing.T) {
	body := map[string]any{
		"auth": map[string]any{
			"ldap": []any{map[string]any{
				"groupsMapping": []any{},
			}},
		},
	}
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, body),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	// AuthLdapMappingList builds the list locally — should return nil even when empty.
	if err := AuthLdapMappingList(ctx, ""); err != nil {
		t.Fatalf("expected nil error on empty mappings, got: %v", err)
	}
}

// AuthLdapMappingAdd — GET then PATCH /api/v2/config/auth

func TestAuthLdapMappingAdd_HappyPath(t *testing.T) {
	// After adding, the updated config is returned from the PATCH.
	updatedConfig := map[string]any{
		"ldap": []any{map[string]any{
			"groupsMapping": []any{
				map[string]any{
					"groupName":      "cn=newgroup,dc=example,dc=com",
					"roleName":       "operator",
					"priority":       float64(2),
					"quotaProfileId": "default",
				},
			},
		}},
	}
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		// GET /api/v2/config?filter=auth
		"/api/v2/config": testutils.JSONHandler(200, authConfigWithMappings()),
		// PATCH /api/v2/config/auth
		"/api/v2/config/auth": testutils.JSONHandler(200, updatedConfig),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	opts := AuthLdapMappingOptions{RoleName: "operator", Priority: 2}
	if err := AuthLdapMappingAdd(ctx, "cn=newgroup,dc=example,dc=com", opts); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
}

func TestAuthLdapMappingAdd_DuplicateGroup(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, authConfigWithMappings()),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	// Use the group name that already exists in authConfigWithMappings.
	opts := AuthLdapMappingOptions{RoleName: "admin", Priority: 1}
	if err := AuthLdapMappingAdd(ctx, "cn=admins,dc=example,dc=com", opts); err == nil {
		t.Fatal("expected error for duplicate group, got nil")
	}
}

func TestAuthLdapMappingAdd_GetError(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.ErrorHandler(500, "internal server error"),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	opts := AuthLdapMappingOptions{RoleName: "operator", Priority: 2}
	if err := AuthLdapMappingAdd(ctx, "cn=newgroup,dc=example,dc=com", opts); err == nil {
		t.Fatal("expected error when GET fails, got nil")
	}
}

// AuthLdapMappingUpdate

func TestAuthLdapMappingUpdate_HappyPath(t *testing.T) {
	updatedConfig := map[string]any{
		"ldap": []any{map[string]any{
			"groupsMapping": []any{
				map[string]any{
					"groupName":      "cn=admins,dc=example,dc=com",
					"roleName":       "superadmin",
					"priority":       float64(5),
					"quotaProfileId": "default",
				},
			},
		}},
	}
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config":      testutils.JSONHandler(200, authConfigWithMappings()),
		"/api/v2/config/auth": testutils.JSONHandler(200, updatedConfig),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	priority := int32(5)
	opts := AuthLdapMappingUpdateOptions{RoleName: "superadmin", Priority: &priority}
	if err := AuthLdapMappingUpdate(ctx, "cn=admins,dc=example,dc=com", opts); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
}

func TestAuthLdapMappingUpdate_NotFound(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, authConfigWithMappings()),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	priority := int32(1)
	opts := AuthLdapMappingUpdateOptions{RoleName: "admin", Priority: &priority}
	if err := AuthLdapMappingUpdate(ctx, "cn=nonexistent,dc=example,dc=com", opts); err == nil {
		t.Fatal("expected error for missing group, got nil")
	}
}

func TestAuthLdapMappingUpdate_GetError(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.ErrorHandler(500, "internal server error"),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	priority := int32(1)
	opts := AuthLdapMappingUpdateOptions{RoleName: "admin", Priority: &priority}
	if err := AuthLdapMappingUpdate(ctx, "cn=admins,dc=example,dc=com", opts); err == nil {
		t.Fatal("expected error when GET fails, got nil")
	}
}

// AuthLdapMappingRemove

func TestAuthLdapMappingRemove_HappyPath(t *testing.T) {
	updatedConfig := map[string]any{
		"ldap": []any{map[string]any{
			"groupsMapping": []any{},
		}},
	}
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config":      testutils.JSONHandler(200, authConfigWithMappings()),
		"/api/v2/config/auth": testutils.JSONHandler(200, updatedConfig),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	if err := AuthLdapMappingRemove(ctx, "cn=admins,dc=example,dc=com", ""); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
}

func TestAuthLdapMappingRemove_NotFound(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, authConfigWithMappings()),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	if err := AuthLdapMappingRemove(ctx, "cn=nonexistent,dc=example,dc=com", ""); err == nil {
		t.Fatal("expected error for missing group, got nil")
	}
}

func TestAuthLdapMappingRemove_GetError(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.ErrorHandler(500, "internal server error"),
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	if err := AuthLdapMappingRemove(ctx, "cn=admins,dc=example,dc=com", ""); err == nil {
		t.Fatal("expected error when GET fails, got nil")
	}
}

// Several LDAP sources

func twoSourcesConfig() map[string]any {
	mapping := func(group string) any {
		return map[string]any{
			"groupName": group, "roleName": "admin", "priority": float64(1),
			"quotaProfileId": "default",
		}
	}
	return map[string]any{
		"auth": map[string]any{
			"ldap": []any{
				map[string]any{"id": "a", "name": "A", "enabled": true, "groupsMapping": []any{mapping("cn=a")}},
				map[string]any{"id": "b", "name": "B", "enabled": false, "groupsMapping": []any{mapping("cn=b")}},
			},
		},
	}
}

func TestGetLdapSourceSeveralNeedsID(t *testing.T) {
	cfg := map[string]any{"ldap": []any{map[string]any{"id": "a"}, map[string]any{"id": "b"}}}
	_, err := getLdapSource(cfg, "")
	if err == nil || !strings.Contains(err.Error(), "several LDAP sources exist, pass --source with one of: a, b") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetLdapSourceSingleDefault(t *testing.T) {
	cfg := map[string]any{"ldap": []any{map[string]any{"id": "only"}}}
	source, err := getLdapSource(cfg, "")
	if err != nil || source["id"] != "only" {
		t.Fatalf("expected the only source, got %v, %v", source, err)
	}
}

func TestGetLdapSourceByIDUnknownAndMissing(t *testing.T) {
	cfg := map[string]any{"ldap": []any{map[string]any{"id": "a"}, map[string]any{"id": "b"}}}
	source, err := getLdapSource(cfg, "b")
	if err != nil || source["id"] != "b" {
		t.Fatalf("expected source b, got %v, %v", source, err)
	}
	if _, err := getLdapSource(cfg, "zzz"); err == nil || err.Error() != `LDAP source "zzz" not found` {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, c := range []map[string]any{nil, {}, {"ldap": []any{}}} {
		if _, err := getLdapSource(c, ""); err == nil || err.Error() != "no LDAP sources configured" {
			t.Fatalf("unexpected error for %v: %v", c, err)
		}
	}
}

func TestMappingAddEditsOnlyTheNamedSource(t *testing.T) {
	var sent map[string]any
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, twoSourcesConfig()),
		"/api/v2/config/auth": func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(body, &sent); err != nil {
				t.Errorf("bad body: %v", err)
			}
			testutils.JSONHandler(200, twoSourcesConfig()["auth"])(w, r)
		},
	})
	defer ts.Close()

	ctx := testutils.SetupTestContext(ts.URL)
	opts := AuthLdapMappingOptions{SourceID: "b", RoleName: "operator", Priority: 2}
	if err := AuthLdapMappingAdd(ctx, "cn=new", opts); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}

	original := twoSourcesConfig()["auth"].(map[string]any)["ldap"].([]any)
	list, ok := sent["ldap"].([]any)
	if !ok || len(list) != 2 {
		t.Fatalf("expected both sources in the body, got %v", sent)
	}
	aSent, _ := json.Marshal(list[0])
	aOrig, _ := json.Marshal(original[0])
	if string(aSent) != string(aOrig) {
		t.Fatalf("source a changed: %s != %s", aSent, aOrig)
	}
	b := list[1].(map[string]any)
	if b["id"] != "b" || b["enabled"] != false || len(b["groupsMapping"].([]any)) != 2 {
		t.Fatalf("source b not edited as expected: %v", b)
	}
	if b["groupsMapping"].([]any)[1].(map[string]any)["groupName"] != "cn=new" {
		t.Fatalf("new mapping missing: %v", b["groupsMapping"])
	}
}

func TestMappingUpdateAndRemoveEditOnlyTheNamedSource(t *testing.T) {
	var sent map[string]any
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, twoSourcesConfig()),
		"/api/v2/config/auth": func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &sent)
			testutils.JSONHandler(200, twoSourcesConfig()["auth"])(w, r)
		},
	})
	defer ts.Close()
	ctx := testutils.SetupTestContext(ts.URL)

	if err := AuthLdapMappingUpdate(ctx, "cn=b", AuthLdapMappingUpdateOptions{SourceID: "b", RoleName: "viewer"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	list := sent["ldap"].([]any)
	if list[1].(map[string]any)["groupsMapping"].([]any)[0].(map[string]any)["roleName"] != "viewer" {
		t.Fatalf("source b not updated: %v", list[1])
	}
	if list[0].(map[string]any)["groupsMapping"].([]any)[0].(map[string]any)["roleName"] != "admin" {
		t.Fatalf("source a changed: %v", list[0])
	}

	if err := AuthLdapMappingRemove(ctx, "cn=a", "a"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	list = sent["ldap"].([]any)
	if len(list[0].(map[string]any)["groupsMapping"].([]any)) != 0 || len(list[1].(map[string]any)["groupsMapping"].([]any)) != 1 {
		t.Fatalf("unexpected lists after remove: %v", list)
	}
}

func TestMappingSeveralSourcesWithoutSourceFails(t *testing.T) {
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, twoSourcesConfig()),
	})
	defer ts.Close()
	ctx := testutils.SetupTestContext(ts.URL)

	if err := AuthLdapMappingList(ctx, ""); err == nil || !strings.Contains(err.Error(), "pass --source") {
		t.Fatalf("expected source error, got %v", err)
	}
	if err := AuthLdapMappingList(ctx, "b"); err != nil {
		t.Fatalf("list b: %v", err)
	}
}

// The server's group mapping has groupName, roleName, priority and quotaProfileId; any other property makes the
// configuration save fail with 400 "property ... should not exist".
func TestMappingAddAndUpdateSendOnlyGroupMappingFields(t *testing.T) {
	var sent map[string]any
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, twoSourcesConfig()),
		"/api/v2/config/auth": func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &sent)
			testutils.JSONHandler(200, twoSourcesConfig()["auth"])(w, r)
		},
	})
	defer ts.Close()
	ctx := testutils.SetupTestContext(ts.URL)
	keysOf := func(m any) []string {
		keys := []string{}
		for k := range m.(map[string]any) {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return keys
	}

	if err := AuthLdapMappingAdd(ctx, "cn=new", AuthLdapMappingOptions{SourceID: "b", RoleName: "operator", Priority: 2}); err != nil {
		t.Fatalf("add: %v", err)
	}
	added := sent["ldap"].([]any)[1].(map[string]any)["groupsMapping"].([]any)[1]
	if got := strings.Join(keysOf(added), ","); got != "groupName,priority,roleName" {
		t.Fatalf("new mapping sent with %s", got)
	}

	priority := int32(3)
	if err := AuthLdapMappingUpdate(ctx, "cn=b", AuthLdapMappingUpdateOptions{SourceID: "b", RoleName: "viewer", Priority: &priority}); err != nil {
		t.Fatalf("update: %v", err)
	}
	updated := sent["ldap"].([]any)[1].(map[string]any)["groupsMapping"].([]any)[0]
	if got := strings.Join(keysOf(updated), ","); got != "groupName,priority,quotaProfileId,roleName" {
		t.Fatalf("updated mapping sent with %s", got)
	}
}

// A server from before multiple LDAP sources sends one ldap object instead of a list; the CLI is released for
// those servers too.
func TestGetLdapSourceSingleObjectFromOlderServer(t *testing.T) {
	block := map[string]any{"groupsMapping": []any{}}
	cfg := map[string]any{"ldap": block}

	source, err := getLdapSource(cfg, "")
	if err != nil || source == nil {
		t.Fatalf("expected the single LDAP configuration, got %v, %v", source, err)
	}
	source["marker"] = true
	if block["marker"] != true {
		t.Fatal("expected the returned map to be the configuration itself, edited in place")
	}
	if _, err := getLdapSource(cfg, "a"); err == nil || !strings.Contains(err.Error(), "--source") {
		t.Fatalf("expected a --source error, got %v", err)
	}
}

func TestMappingAddOnOlderServerSendsTheSingleObject(t *testing.T) {
	older := func() map[string]any {
		return map[string]any{"auth": map[string]any{"ldap": map[string]any{
			"server":        map[string]any{"url": "ldap://x"},
			"groupsMapping": []any{map[string]any{"groupName": "cn=a", "roleName": "admin", "priority": float64(1)}},
		}}}
	}
	var sent map[string]any
	ts := testutils.NewTestServer(map[string]http.HandlerFunc{
		"/api/v2/config": testutils.JSONHandler(200, older()),
		"/api/v2/config/auth": func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &sent)
			testutils.JSONHandler(200, older()["auth"])(w, r)
		},
	})
	defer ts.Close()
	ctx := testutils.SetupTestContext(ts.URL)

	if err := AuthLdapMappingAdd(ctx, "cn=new", AuthLdapMappingOptions{RoleName: "operator", Priority: 2}); err != nil {
		t.Fatalf("add: %v", err)
	}
	block, ok := sent["ldap"].(map[string]any)
	if !ok {
		t.Fatalf("expected the ldap object back, got %v", sent["ldap"])
	}
	if mappings := block["groupsMapping"].([]any); len(mappings) != 2 || mappings[1].(map[string]any)["groupName"] != "cn=new" {
		t.Fatalf("unexpected mappings: %v", block["groupsMapping"])
	}
	if block["server"].(map[string]any)["url"] != "ldap://x" {
		t.Fatalf("server settings not sent back: %v", block)
	}
}
