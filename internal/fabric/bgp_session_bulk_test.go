package fabric

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/metalsoft-io/metalcloud-cli/internal/testutils"
)

func bulkLinkItem(id int, extra map[string]any) map[string]any {
	item := map[string]any{
		"id": id, "networkFabricId": 1, "linkType": "point-to-point", "status": "active",
		"revision": "1", "createdTimestamp": "2024-01-01T00:00:00Z", "updatedTimestamp": "2024-01-01T00:00:00Z",
	}
	for k, v := range extra {
		item[k] = v
	}
	return item
}

func bulkSessionItem(id int, linkId int, status string) map[string]any {
	return map[string]any{
		"id": id, "networkFabricId": 1, "networkFabricLinkId": linkId, "name": "BGP-x",
		"bgpNumbering": "numbered", "bgpLinkConfiguration": "active", "status": status,
		"revision": "1", "createdTimestamp": "2024-01-01T00:00:00Z", "updatedTimestamp": "2024-01-01T00:00:00Z",
	}
}

// Link 3 and 8 are the only switch-to-switch links without a live session: 4 has one,
// 5 goes to an external system, 6 is in a link aggregation, 7 is being deleted and
// the session on 8 is being deleted.
var bulkLinks = []any{
	bulkLinkItem(3, nil),
	bulkLinkItem(4, nil),
	bulkLinkItem(5, map[string]any{"externalSystemId": 7}),
	bulkLinkItem(6, map[string]any{"networkFabricLinkAggregationId": 2}),
	bulkLinkItem(7, map[string]any{"status": "deleted"}),
	bulkLinkItem(8, nil),
}

var bulkSessions = []any{
	bulkSessionItem(20, 4, "active"),
	bulkSessionItem(21, 8, "deleted"),
}

func newBulkServer(t *testing.T, rec *subResRecorder, fabric map[string]any, failLinkId int64) *httptest.Server {
	t.Helper()
	createSession := func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			LinkId int64 `json:"linkId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload.LinkId == failLinkId {
			testutils.JSONHandler(500, map[string]any{"message": "boom"})(w, r)
			return
		}
		testutils.JSONHandler(201, bulkSessionItem(100+int(payload.LinkId), int(payload.LinkId), "draft"))(w, r)
	}
	routes := map[string]http.HandlerFunc{
		"/api/v2/network-fabrics/1":       testutils.JSONHandler(200, fabric),
		"/api/v2/network-fabrics/1/links": testutils.JSONHandler(200, testutils.PaginatedResponse(bulkLinks, 1, 1)),
		"/api/v2/network-fabrics/1/bgp-sessions": methodRouter(map[string]http.HandlerFunc{
			http.MethodGet:  testutils.JSONHandler(200, testutils.PaginatedResponse(bulkSessions, 1, 1)),
			http.MethodPost: createSession,
		}),
	}
	wrapped := make(map[string]http.HandlerFunc, len(routes))
	for path, handler := range routes {
		wrapped[path] = rec.wrap(handler)
	}
	return testutils.NewTestServer(wrapped)
}

func bulkOptions(mutate func(*BgpSessionBulkOptions)) BgpSessionBulkOptions {
	opts := BgpSessionBulkOptions{
		BgpNumbering:         "inherited",
		BgpLinkConfiguration: "active",
		Concurrency:          DefaultBgpSessionBulkConcurrency,
	}
	mutate(&opts)
	return opts
}

func (r *subResRecorder) createBodies() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	bodies := []string{}
	for _, req := range r.reqs {
		if req.Method == http.MethodPost {
			bodies = append(bodies, req.Body)
		}
	}
	return bodies
}

func createdLinkIds(t *testing.T, bodies []string) []int64 {
	t.Helper()
	ids := []int64{}
	for _, body := range bodies {
		var payload struct {
			LinkId int64 `json:"linkId"`
		}
		if err := json.Unmarshal([]byte(body), &payload); err != nil {
			t.Fatalf("bad create body %q: %v", body, err)
		}
		ids = append(ids, payload.LinkId)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func TestBgpSessionCreateBulkAllLinks(t *testing.T) {
	rec := &subResRecorder{}
	srv := newBulkServer(t, rec, subResFabricItem, 0)
	defer srv.Close()
	ctx := setupTestContext(srv.URL)

	out := runSubRes(t, func() error {
		return BgpSessionCreateBulk(ctx, "1", bulkOptions(func(o *BgpSessionBulkOptions) {
			o.AllLinks = true
			o.BgpNumbering = "unnumbered"
			o.CustomVariables = []string{"asn=65000", "note=a=b"}
			o.Concurrency = 3
		}))
	})

	bodies := rec.createBodies()
	if got := createdLinkIds(t, bodies); len(got) != 2 || got[0] != 3 || got[1] != 8 {
		t.Fatalf("expected sessions on links [3 8], got %v", got)
	}
	for _, body := range bodies {
		for _, want := range []string{`"bgpNumbering":"unnumbered"`, `"bgpLinkConfiguration":"active"`, `"asn":"65000"`, `"note":"a=b"`} {
			if !strings.Contains(body, want) {
				t.Errorf("create body missing %s: %s", want, body)
			}
		}
	}
	for _, want := range []string{`"networkFabricLinkId":3`, `"networkFabricLinkId":8`} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %s: %s", want, out)
		}
	}
}

func TestBgpSessionCreateBulkLinkIds(t *testing.T) {
	rec := &subResRecorder{}
	srv := newBulkServer(t, rec, subResFabricItem, 0)
	defer srv.Close()
	ctx := setupTestContext(srv.URL)

	// Given by ID, a link to an external system is configured too; 4 already has a session.
	runSubRes(t, func() error {
		return BgpSessionCreateBulk(ctx, "1", bulkOptions(func(o *BgpSessionBulkOptions) {
			o.LinkIds = []string{"3", "4", "5", "3"}
		}))
	})

	if got := createdLinkIds(t, rec.createBodies()); len(got) != 2 || got[0] != 3 || got[1] != 5 {
		t.Fatalf("expected sessions on links [3 5], got %v", got)
	}
}

func TestBgpSessionCreateBulkDryRun(t *testing.T) {
	rec := &subResRecorder{}
	srv := newBulkServer(t, rec, subResFabricItem, 0)
	defer srv.Close()
	ctx := setupTestContext(srv.URL)

	out := runSubRes(t, func() error {
		return BgpSessionCreateBulk(ctx, "1", bulkOptions(func(o *BgpSessionBulkOptions) {
			o.AllLinks = true
			o.DryRun = true
		}))
	})

	if bodies := rec.createBodies(); len(bodies) != 0 {
		t.Fatalf("dry-run must not create sessions, got %d create requests", len(bodies))
	}
	for _, want := range []string{`"linkId":3`, `"linkId":8`} {
		if !strings.Contains(out, want) {
			t.Errorf("dry-run output missing %s: %s", want, out)
		}
	}
	if strings.Contains(out, `"linkId":4`) {
		t.Errorf("dry-run output lists link 4, which already has a session: %s", out)
	}
}

func TestBgpSessionCreateBulkReportsFailedLinks(t *testing.T) {
	rec := &subResRecorder{}
	srv := newBulkServer(t, rec, subResFabricItem, 8)
	defer srv.Close()
	ctx := setupTestContext(srv.URL)

	var err error
	out := testutils.CaptureStdout(t, func() {
		err = BgpSessionCreateBulk(ctx, "1", bulkOptions(func(o *BgpSessionBulkOptions) { o.AllLinks = true }))
	})

	if err == nil || !strings.Contains(err.Error(), "link 8") {
		t.Fatalf("expected an error naming link 8, got %v", err)
	}
	if !strings.Contains(out, `"networkFabricLinkId":3`) {
		t.Errorf("the session on link 3 should still be created and printed: %s", out)
	}
}

func TestBgpSessionCreateBulkStopsWhileFabricDeploys(t *testing.T) {
	deploying := map[string]any{}
	for k, v := range subResFabricItem {
		deploying[k] = v
	}
	deploying["deployId"] = 99

	rec := &subResRecorder{}
	srv := newBulkServer(t, rec, deploying, 0)
	defer srv.Close()
	ctx := setupTestContext(srv.URL)

	err := BgpSessionCreateBulk(ctx, "1", bulkOptions(func(o *BgpSessionBulkOptions) { o.AllLinks = true }))
	if err == nil || !strings.Contains(err.Error(), "deploy in progress") {
		t.Fatalf("expected a deploy-in-progress error, got %v", err)
	}
	if bodies := rec.createBodies(); len(bodies) != 0 {
		t.Fatalf("expected no create requests, got %d", len(bodies))
	}
}

func TestBgpSessionCreateBulkRejectsBadInput(t *testing.T) {
	cases := map[string]func(*BgpSessionBulkOptions){
		"no links and no --all":  func(o *BgpSessionBulkOptions) {},
		"links and --all":        func(o *BgpSessionBulkOptions) { o.LinkIds = []string{"3"}; o.AllLinks = true },
		"bad numbering":          func(o *BgpSessionBulkOptions) { o.AllLinks = true; o.BgpNumbering = "auto" },
		"bad link configuration": func(o *BgpSessionBulkOptions) { o.AllLinks = true; o.BgpLinkConfiguration = "on" },
		"zero concurrency":       func(o *BgpSessionBulkOptions) { o.AllLinks = true; o.Concurrency = 0 },
		"bad custom variable":    func(o *BgpSessionBulkOptions) { o.AllLinks = true; o.CustomVariables = []string{"novalue"} },
		"unknown link":           func(o *BgpSessionBulkOptions) { o.LinkIds = []string{"3", "99"} },
		"non-numeric link":       func(o *BgpSessionBulkOptions) { o.LinkIds = []string{"leaf-1"} },
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			rec := &subResRecorder{}
			srv := newBulkServer(t, rec, subResFabricItem, 0)
			defer srv.Close()
			ctx := setupTestContext(srv.URL)

			if err := BgpSessionCreateBulk(ctx, "1", bulkOptions(mutate)); err == nil {
				t.Fatal("expected an error")
			}
			if bodies := rec.createBodies(); len(bodies) != 0 {
				t.Fatalf("expected no create requests, got %d", len(bodies))
			}
		})
	}
}
