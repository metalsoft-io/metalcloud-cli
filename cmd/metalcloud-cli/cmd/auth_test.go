package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newAuthTestServer() *httptest.Server {
	mux := newMux(allPerms, func(mux *http.ServeMux) {
		mux.HandleFunc("/api/v2/config", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"auth": map[string]interface{}{
					"ldap": map[string]interface{}{
						"server":        map[string]interface{}{},
						"groupsMapping": []interface{}{},
						"profileMapping": map[string]interface{}{
							"userExternalIdentifier": map[string]interface{}{},
							"username":               map[string]interface{}{},
							"email":                  map[string]interface{}{},
							"role":                   map[string]interface{}{},
						},
					},
				},
			})
		})
	})
	return httptest.NewServer(mux)
}

func TestAuthHelp(t *testing.T) {
	out, err := runCLI(t, nil, "auth", "--help")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "auth") {
		t.Errorf("expected help output to contain 'auth', got: %s", out)
	}
}

func TestAuthLdapHelp(t *testing.T) {
	out, err := runCLI(t, nil, "auth", "ldap", "--help")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.ToLower(out), "ldap") {
		t.Errorf("expected help output to contain 'ldap', got: %s", out)
	}
}

func TestAuthLdapMappingListAlias(t *testing.T) {
	srv := newAuthTestServer()
	defer srv.Close()

	_, err := runCLI(t, srv, "authentication", "ldap", "mapping-ls")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// mapping-update leaves the priority alone unless --priority is given; the flag's default must not overwrite it.
func TestAuthLdapMappingUpdateKeepsPriorityUnlessGiven(t *testing.T) {
	authConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"ldap": []interface{}{map[string]interface{}{
				"id": "ldap",
				"groupsMapping": []interface{}{map[string]interface{}{
					"groupName": "Admins", "roleName": "admin", "priority": 1, "quotaProfileId": "default",
				}},
			}},
		}
	}
	var sent map[string]interface{}
	mux := newMux(allPerms, func(mux *http.ServeMux) {
		mux.HandleFunc("/api/v2/config", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"auth": authConfig()})
		})
		mux.HandleFunc("/api/v2/config/auth", func(w http.ResponseWriter, r *http.Request) {
			sent = nil
			_ = json.NewDecoder(r.Body).Decode(&sent)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(authConfig())
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	sentMapping := func() map[string]interface{} {
		return sent["ldap"].([]interface{})[0].(map[string]interface{})["groupsMapping"].([]interface{})[0].(map[string]interface{})
	}

	if _, err := runCLI(t, srv, "auth", "ldap", "mapping-update", "Admins", "--role-name", "viewer"); err != nil {
		t.Fatalf("role-only update: %v", err)
	}
	if got := sentMapping(); got["roleName"] != "viewer" || got["priority"] != float64(1) {
		t.Fatalf("role-only update sent %v, want roleName viewer and priority 1", got)
	}

	if _, err := runCLI(t, srv, "auth", "ldap", "mapping-update", "Admins", "--priority", "0"); err != nil {
		t.Fatalf("priority-only update: %v", err)
	}
	if got := sentMapping(); got["roleName"] != "admin" || got["priority"] != float64(0) {
		t.Fatalf("priority-only update sent %v, want roleName admin and priority 0", got)
	}
}
