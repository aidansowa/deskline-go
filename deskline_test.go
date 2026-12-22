package deskline

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPaginationIdempotencyErrorWebhook(t *testing.T) {
	calls := 0
	var idem string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method == "POST" {
			idem = r.Header.Get("Idempotency-Key")
			fmt.Fprint(w, `{"data":{"id":"1"}}`)
			return
		}
		if strings.Contains(r.URL.RawQuery, "cursor=abc") {
			fmt.Fprint(w, `{"data":[{"id":"2"}]}`)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"1"}],"nextCursor":"abc"}`)
	}))
	defer srv.Close()
	c := New(srv.URL, "sk_test")
	all, err := c.ListAllRecords(context.Background(), "conn_1", RecordCustomers, ListOptions{})
	if err != nil || len(all) != 2 {
		t.Fatalf("pagination %v %v", all, err)
	}
	if _, err := c.CreateCustomer(context.Background(), "conn_1", Input{"name": "A"}); err != nil || idem == "" {
		t.Fatalf("idempotency %q %v", idem, err)
	}
	if len(RecordTypes) != 63 {
		t.Fatalf("record types %d", len(RecordTypes))
	}
	ts := time.Now().Unix()
	body := []byte(`{"id":"evt_1"}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write([]byte(strconv.FormatInt(ts, 10) + "."))
	mac.Write(body)
	hdr := "t=" + strconv.FormatInt(ts, 10) + ",v1=" + hex.EncodeToString(mac.Sum(nil))
	if !VerifyWebhookSignature("secret", body, hdr, 0) {
		t.Fatal("webhook")
	}
	_ = calls
}
func TestTypedError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(409)
		fmt.Fprint(w, `{"error":{"code":"DUPLICATE","message":"dup","fix":"rename","guideUrl":"/help/x","details":{"requestId":"req_1"}}}`)
	}))
	defer srv.Close()
	_, err := New(srv.URL, "k").GetCustomer(context.Background(), "c", "1")
	e, ok := err.(*Error)
	if !ok || e.Code != "DUPLICATE" || e.RequestID != "req_1" {
		t.Fatalf("%#v", err)
	}
}
func TestUnifiedPlatform(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/v1/platform/dispatch":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["cursor"] == "1" {
				fmt.Fprint(w, `{"sandbox":true,"liveVerified":false,"data":[{"id":"b"}],"pagination":{"limit":1,"cursor":"1","nextCursor":null,"hasMore":false,"totalSample":2},"dispatch":{"sent":false}}`)
				return
			}
			fmt.Fprint(w, `{"sandbox":true,"liveVerified":false,"data":[{"id":"a"}],"pagination":{"limit":1,"cursor":"0","nextCursor":"1","hasMore":true,"totalSample":2},"dispatch":{"sent":false}}`)
		case "/v1/platform/logs/export":
			fmt.Fprint(w, "id,requestId\n")
		default:
			fmt.Fprint(w, `{"sandbox":true,"liveVerified":false,"data":[]}`)
		}
	}))
	defer srv.Close()
	c := New(srv.URL, "session_test")
	all, err := c.ListAllUnifiedDispatch(context.Background(), PlatformDispatchInput{ConsumerID: "eu_1", ServiceID: "hubspot", Resource: "companies", Limit: 1, Scopes: []string{"companies:read"}, Mappings: []PlatformMappingRule{{SourceField: "name", TargetField: "label", Transform: "upper"}}})
	if err != nil || len(all) != 2 {
		t.Fatalf("dispatch pagination %v %v", all, err)
	}
	if _, err := c.CreateVaultSession(context.Background(), PlatformVaultSessionInput{ConsumerID: "eu_1", ServiceID: "hubspot", Mode: "embed", EmbedOrigin: "https://app.example.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetVaultSession(context.Background(), "vs_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RevokeVaultSession(context.Background(), "vs_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PreviewPlatformMapping(context.Background(), map[string]any{"name": "Acme"}, []PlatformMappingRule{{SourceField: "name", TargetField: "label"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SavePlatformMappings(context.Background(), []PlatformMappingRule{{SourceField: "name", TargetField: "label"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListPlatformScopes(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SavePlatformScopes(context.Background(), []string{"companies:read"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListPlatformLogs(context.Background(), "mcp", "", "", "", 5); err != nil {
		t.Fatal(err)
	}
	csv, err := c.ExportPlatformLogsCsv(context.Background(), 5)
	if err != nil || !strings.Contains(csv, "id,requestId") {
		t.Fatalf("csv %q %v", csv, err)
	}
	want := []string{"POST /v1/platform/dispatch", "POST /v1/platform/vault/sessions", "GET /v1/platform/vault/sessions/vs_1", "POST /v1/platform/vault/sessions/vs_1/revoke", "POST /v1/platform/mappings/preview", "PUT /v1/platform/mappings", "GET /v1/platform/scopes", "PUT /v1/platform/scopes", "GET /v1/platform/logs", "GET /v1/platform/logs/export"}
	joined := strings.Join(seen, "\n")
	for _, w := range want {
		if !strings.Contains(joined, w) {
			t.Fatalf("missing %s in %s", w, joined)
		}
	}
}
