/*
Copyright 2024 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package clients

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pkg/errors"
)

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestNewClient(t *testing.T) {
	cfg := Config{
		BaseURL: "https://api.signoz.io",
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.config.BaseURL != cfg.BaseURL {
		t.Errorf("Expected BaseURL %s, got %s", cfg.BaseURL, client.config.BaseURL)
	}

	if client.config.APIKey != cfg.APIKey {
		t.Errorf("Expected APIKey %s, got %s", cfg.APIKey, client.config.APIKey)
	}

	if client.httpClient == nil {
		t.Error("HTTP client is nil")
	}

	if client.httpClient.Timeout != 30*time.Second {
		t.Errorf("Expected timeout 30s, got %v", client.httpClient.Timeout)
	}
}

func TestClient_CreateDashboard(t *testing.T) {
	// Create a test server that returns a successful response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if r.URL.Path != "/api/v2/dashboards" {
			t.Errorf("Expected path /api/v2/dashboards, got %s", r.URL.Path)
		}

		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		if r.Header.Get("SIGNOZ-API-KEY") != "test-key" {
			t.Errorf("Expected SIGNOZ-API-KEY test-key, got %s", r.Header.Get("SIGNOZ-API-KEY"))
		}

		response := DashboardResponse{
			Status: "success",
			Data: &DashboardData{
				ID:          "dashboard-123",
				UUID:        "uuid-456",
				Title:       "Test Dashboard",
				Description: "Test description",
				Tags:        []string{"test"},
				CreatedAt:   "2023-01-01T00:00:00Z",
				UpdatedAt:   "2023-01-01T00:00:00Z",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	dashboard := &DashboardData{
		Title:       "Test Dashboard",
		Description: "Test description",
		Tags:        []string{"test"},
		Widgets:     []interface{}{},
	}

	result, err := client.CreateDashboard(context.Background(), dashboard)
	if err != nil {
		t.Fatalf("CreateDashboard failed: %v", err)
	}

	if result.ID != "dashboard-123" {
		t.Errorf("Expected ID dashboard-123, got %s", result.ID)
	}

	if result.Title != "Test Dashboard" {
		t.Errorf("Expected title 'Test Dashboard', got %s", result.Title)
	}
}

func TestClient_GetDashboard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected GET method, got %s", r.Method)
		}

		if r.URL.Path != "/api/v2/dashboards/dashboard-123" {
			t.Errorf("Expected path /api/v2/dashboards/dashboard-123, got %s", r.URL.Path)
		}

		response := DashboardResponse{
			Status: "success",
			Data: &DashboardData{
				ID:          "dashboard-123",
				UUID:        "uuid-456",
				Title:       "Test Dashboard",
				Description: "Test description",
				Tags:        []string{"test"},
				CreatedAt:   "2023-01-01T00:00:00Z",
				UpdatedAt:   "2023-01-01T00:00:00Z",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	result, err := client.GetDashboard(context.Background(), "dashboard-123")
	if err != nil {
		t.Fatalf("GetDashboard failed: %v", err)
	}

	if result.ID != "dashboard-123" {
		t.Errorf("Expected ID dashboard-123, got %s", result.ID)
	}
}

func TestClient_DeleteDashboard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("Expected DELETE method, got %s", r.Method)
		}

		if r.URL.Path != "/api/v2/dashboards/dashboard-123" {
			t.Errorf("Expected path /api/v2/dashboards/dashboard-123, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	cfg := Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	err := client.DeleteDashboard(context.Background(), "dashboard-123")
	if err != nil {
		t.Fatalf("DeleteDashboard failed: %v", err)
	}
}

func TestClient_DeleteDashboardV2(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("Expected DELETE method, got %s", r.Method)
		}

		if r.URL.Path != "/api/v2/dashboards/dashboard-uuid-123" {
			t.Errorf("Expected path /api/v2/dashboards/dashboard-uuid-123, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	cfg := Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	err := client.DeleteDashboardV2(context.Background(), "dashboard-uuid-123")
	if err != nil {
		t.Fatalf("DeleteDashboardV2 failed: %v", err)
	}
}

func TestClient_CreateRule(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if r.URL.Path != "/api/v2/rules" {
			t.Errorf("Expected path /api/v2/rules, got %s", r.URL.Path)
		}

		response := RuleResponse{
			Status: "success",
			Data: &RuleData{
				ID:        "rule-123",
				AlertName: "Test Alert",
				AlertType: "METRIC_BASED_ALERT",
				Evaluation: &RuleEvaluation{
					Kind: "rolling",
					Spec: RuleEvaluationSpec{EvalWindow: "5m", Frequency: "1m"},
				},
				Disabled:  false,
				CreatedAt: "2023-01-01T00:00:00Z",
				UpdatedAt: "2023-01-01T00:00:00Z",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	rule := &RulePayload{
		AlertName: "Test Alert",
		AlertType: "METRIC_BASED_ALERT",
		Condition: map[string]interface{}{"test": "condition"},
		Disabled:  false,
	}

	result, err := client.CreateRule(context.Background(), rule)
	if err != nil {
		t.Fatalf("CreateRule failed: %v", err)
	}

	if result.ID != "rule-123" {
		t.Errorf("Expected ID rule-123, got %s", result.ID)
	}

	if result.AlertName != "Test Alert" {
		t.Errorf("Expected AlertName 'Test Alert', got %s", result.AlertName)
	}
}

// TestClient_RulePayload_OmitsRejectedFields locks in the v2 write contract.
// POST/PUT /api/v2/rules rejects any key outside its allowlist with 400
// `unknown field "x" in alert rule`. The fields the v1 API accepted -
// evalWindow, frequency, preferredChannels, severity - are all gone, and a
// payload that still carried them would fail every reconcile.
func TestClient_RulePayload_OmitsRejectedFields(t *testing.T) {
	body, err := json.Marshal(&RulePayload{
		AlertName:  "Test Alert",
		AlertType:  "METRIC_BASED_ALERT",
		RuleType:   "threshold_rule",
		Condition:  map[string]interface{}{"test": "condition"},
		Disabled:   false,
		Version:    "v5",
		Evaluation: &RuleEvaluation{Kind: "rolling", Spec: RuleEvaluationSpec{EvalWindow: "5m", Frequency: "1m"}},
	})
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	var fields map[string]interface{}
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	for _, rejected := range []string{"evalWindow", "frequency", "preferredChannels", "severity", "id"} {
		if _, present := fields[rejected]; present {
			t.Errorf("payload must not carry %q: POST/PUT /api/v2/rules rejects it as an unknown field", rejected)
		}
	}

	if _, present := fields["evaluation"]; !present {
		t.Error("payload must carry evaluation: it is the only place the window and frequency are accepted")
	}
}

// TestClient_CreateRule_SerialisesEvaluationBlock guards the wire shape of the
// window/frequency block. On the v2 API evaluation is the only accepted
// carrier for them - the top-level evalWindow/frequency fields are rejected
// outright - so this asserts the client actually serialises evaluation,
// schemaVersion and notificationSettings, not merely that the struct has the
// fields.
func TestClient_CreateRule_SerialisesEvaluationBlock(t *testing.T) {
	var captured map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}
		if err := json.Unmarshal(body, &captured); err != nil {
			t.Fatalf("failed to unmarshal request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(RuleResponse{
			Status: "success",
			Data:   &RuleData{ID: "rule-123"},
		})
	}))
	defer server.Close()

	client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

	rule := &RulePayload{
		AlertName: "Test Alert",
		AlertType: "LOG_BASED_ALERT",
		Condition: map[string]interface{}{"test": "condition"},
		Evaluation: &RuleEvaluation{
			Kind: "rolling",
			Spec: RuleEvaluationSpec{EvalWindow: "5m", Frequency: "1m"},
		},
		SchemaVersion: "v2alpha1",
		NotificationSettings: &RuleNotificationSettings{
			Renotify:  RuleRenotify{Enabled: false, Interval: "30m"},
			UsePolicy: false,
		},
	}

	if _, err := client.CreateRule(context.Background(), rule); err != nil {
		t.Fatalf("CreateRule failed: %v", err)
	}

	evaluation, ok := captured["evaluation"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected evaluation object on the wire, got %v", captured["evaluation"])
	}
	if evaluation["kind"] != "rolling" {
		t.Errorf("expected evaluation.kind 'rolling', got %v", evaluation["kind"])
	}
	spec, ok := evaluation["spec"].(map[string]interface{})
	if !ok || spec["evalWindow"] != "5m" || spec["frequency"] != "1m" {
		t.Errorf("expected evaluation.spec {evalWindow:5m, frequency:1m}, got %v", evaluation["spec"])
	}

	if captured["schemaVersion"] != "v2alpha1" {
		t.Errorf("expected schemaVersion 'v2alpha1' on the wire, got %v", captured["schemaVersion"])
	}

	if _, ok := captured["notificationSettings"].(map[string]interface{}); !ok {
		t.Errorf("expected notificationSettings object on the wire, got %v", captured["notificationSettings"])
	}
}

func TestClient_GetRule(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected GET method, got %s", r.Method)
		}
		if r.URL.Path != "/api/v2/rules/rule-123" {
			t.Errorf("Expected path /api/v2/rules/rule-123, got %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(RuleResponse{
			Status: "success",
			Data: &RuleData{
				ID:        "rule-123",
				AlertName: "Test Alert",
				AlertType: "LOGS_BASED_ALERT",
				Evaluation: &RuleEvaluation{
					Kind: "rolling",
					Spec: RuleEvaluationSpec{EvalWindow: "5m", Frequency: "1m"},
				},
			},
		})
	}))
	defer server.Close()

	client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

	rule, err := client.GetRule(context.Background(), "rule-123")
	if err != nil {
		t.Fatalf("GetRule failed: %v", err)
	}
	if rule == nil || rule.ID != "rule-123" {
		t.Fatalf("expected rule-123, got %v", rule)
	}
	if rule.Evaluation == nil || rule.Evaluation.Spec.EvalWindow != "5m" {
		t.Errorf("expected the evaluation block to be decoded, got %v", rule.Evaluation)
	}
}

// TestClient_UpdateRule_HandlesNoContent covers the v2 update response: 204
// with an empty body. The v1 API returned {status, data:"rule successfully
// edited"}; decoding the v2 response as that shape fails on the empty body,
// so the client must not try.
func TestClient_UpdateRule_HandlesNoContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("Expected PUT method, got %s", r.Method)
		}
		if r.URL.Path != "/api/v2/rules/rule-123" {
			t.Errorf("Expected path /api/v2/rules/rule-123, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

	if _, err := client.UpdateRule(context.Background(), "rule-123", &RulePayload{
		AlertName: "Test Alert",
		AlertType: "METRIC_BASED_ALERT",
		Condition: map[string]interface{}{"test": "condition"},
	}); err != nil {
		t.Fatalf("UpdateRule failed on a 204 response: %v", err)
	}
}

func TestClient_DeleteRule(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("Expected DELETE method, got %s", r.Method)
		}
		if r.URL.Path != "/api/v2/rules/rule-123" {
			t.Errorf("Expected path /api/v2/rules/rule-123, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

	if err := client.DeleteRule(context.Background(), "rule-123"); err != nil {
		t.Fatalf("DeleteRule failed: %v", err)
	}
}

// TestClient_ListRules_Paginates covers the v3 list shape: the rules array is
// nested under data.rules, the response is paginated (20 by default, data.total
// carries the full count), and the page size may be smaller than requested.
// A client that assumed data was the array, or that stopped after one page,
// would see a fraction of the fleet.
func TestClient_ListRules_Paginates(t *testing.T) {
	var offsets []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/rules" {
			t.Errorf("Expected path /api/v3/rules, got %s", r.URL.Path)
		}
		offset := r.URL.Query().Get("offset")
		offsets = append(offsets, offset)

		type page struct {
			Status string `json:"status"`
			Data   struct {
				Rules []*RuleData `json:"rules"`
				Total int         `json:"total"`
			} `json:"data"`
		}
		var resp page
		resp.Status = "success"
		resp.Data.Total = 3

		// Deliberately return two rows per page regardless of the requested
		// limit, to prove the client advances by rows received.
		switch offset {
		case "0":
			resp.Data.Rules = []*RuleData{{ID: "r1"}, {ID: "r2"}}
		case "2":
			resp.Data.Rules = []*RuleData{{ID: "r3"}}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

	rules, err := client.ListRules(context.Background())
	if err != nil {
		t.Fatalf("ListRules failed: %v", err)
	}
	if len(rules) != 3 {
		t.Fatalf("expected 3 rules across 2 pages, got %d", len(rules))
	}
	if len(offsets) != 2 || offsets[0] != "0" || offsets[1] != "2" {
		t.Errorf("expected offsets [0 2], got %v", offsets)
	}
}

func TestClient_CreateChannel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if r.URL.Path != "/api/v1/channels" {
			t.Errorf("Expected path /api/v1/channels, got %s", r.URL.Path)
		}

		response := ChannelResponse{
			Status: "success",
			Data: &ChannelData{
				ID:        "1",
				Name:      "Test Channel",
				Type:      "slack",
				CreatedAt: "2023-01-01T00:00:00Z",
				UpdatedAt: "2023-01-01T00:00:00Z",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	channel := &ChannelData{
		Name: "Test Channel",
		Type: "slack",
	}

	result, err := client.CreateChannel(context.Background(), channel)
	if err != nil {
		t.Fatalf("CreateChannel failed: %v", err)
	}

	if result.ID != "1" {
		t.Errorf("Expected ID 1, got %s", result.ID)
	}

	if result.Name != "Test Channel" {
		t.Errorf("Expected Name 'Test Channel', got %s", result.Name)
	}
}

func TestClient_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": "Invalid request"}`))
	}))
	defer server.Close()

	cfg := Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}

	client := NewClient(cfg)

	_, err := client.GetDashboard(context.Background(), "non-existent")
	if err == nil {
		t.Fatal("Expected error for 400 status code")
	}

	if !contains(err.Error(), "API error") {
		t.Errorf("Expected API error, got %v", err)
	}
}

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "404 error",
			err:      errors.New("API error: 404 Not Found"),
			expected: true,
		},
		{
			name:     "not found error",
			err:      errors.New("resource not found"),
			expected: true,
		},
		{
			name:     "other error",
			err:      errors.New("API error: 500 Internal Server Error"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsNotFound(tt.err)
			if result != tt.expected {
				t.Errorf("IsNotFound(%v) = %v, expected %v", tt.err, result, tt.expected)
			}
		})
	}
}

// The V2 list endpoint nests results under data.dashboards and reports the
// unpaginated count in data.total. Decoding it as a bare array yields an empty
// list with no error, and omitting limit= silently truncates at 20 while still
// reporting the full total - both make existing dashboards look absent.
func TestClient_ListDashboardsV2_ParsesEnvelopeAndRequestsLimit(t *testing.T) {
	var gotPath, gotLimit string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotLimit = r.URL.Query().Get("limit")

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"data": map[string]interface{}{
				"total":      32,
				"dashboards": []map[string]interface{}{{"id": "a", "name": "alpha"}},
			},
		})
	}))
	defer server.Close()

	client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

	got, err := client.ListDashboardsV2(context.Background())
	if err != nil {
		t.Fatalf("ListDashboardsV2 failed: %v", err)
	}

	if gotPath != "/api/v2/dashboards" {
		t.Errorf("Expected path /api/v2/dashboards, got %s", gotPath)
	}

	if gotLimit == "" {
		t.Error("Expected an explicit limit query parameter; without it SigNoz truncates at 20")
	}

	if len(got) != 1 || got[0].Name != "alpha" {
		t.Fatalf("Expected 1 dashboard named alpha, got %+v", got)
	}
}

func TestClient_FindDashboardV2ByName(t *testing.T) {
	tests := []struct {
		name      string
		wantName  string
		wantID    string
		wantEmpty bool
	}{
		{name: "alpha", wantName: "alpha", wantID: "id-alpha"},
		{name: "missing-one", wantEmpty: true},
		{name: "", wantEmpty: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"status": "success",
					"data": map[string]interface{}{
						"total": 2,
						"dashboards": []map[string]interface{}{
							{"id": "id-alpha", "name": "alpha"},
							{"id": "id-beta", "name": "beta"},
						},
					},
				})
			}))
			defer server.Close()

			client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

			got, err := client.FindDashboardV2ByName(context.Background(), tt.name)
			if err != nil {
				t.Fatalf("FindDashboardV2ByName failed: %v", err)
			}

			if tt.wantEmpty {
				if got != nil {
					t.Errorf("Expected nil dashboard for %q, got %+v", tt.name, got)
				}
				return
			}

			if got == nil {
				t.Fatalf("Expected to find %q, got nil", tt.name)
			}
			if got.ID != tt.wantID {
				t.Errorf("Expected id %s, got %s", tt.wantID, got.ID)
			}
		})
	}
}

// SigNoz stores a slug of the title, not the title. Every title below is a
// real one from flux-crossplane-signoz, paired with the name SigNoz actually
// holds it under.
func TestSlugifyDashboardName(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"Hosts Overview", "hosts-overview"},
		{"CoreDNS Monitoring", "coredns-monitoring"},
		{"Bitcoin Knots Node", "bitcoin-knots-node"},
		{"Kubernetes Cluster Overview", "kubernetes-cluster-overview"},
		{"Backup Registry Dashboard", "backup-registry-dashboard"},
		{"Vaultwarden", "vaultwarden"},
		{"TLS Certificate Expiry Monitoring", "tls-certificate-expiry-monitoring"},
		{"  Padded   Title  ", "padded-title"},
		{"SigNoz Provider Monitoring", "signoz-provider-monitoring"},
		{"", ""},
	}

	for _, tt := range tests {
		if got := SlugifyDashboardName(tt.title); got != tt.want {
			t.Errorf("SlugifyDashboardName(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}

func TestDashboardNameCandidates(t *testing.T) {
	tests := []struct {
		name   string
		title  string
		crName string
		want   []string
	}{
		{
			name:   "slug differs from cr name",
			title:  "Bitcoin Knots Node",
			crName: "bitcoind-node",
			want:   []string{"bitcoin-knots-node", "Bitcoin Knots Node", "bitcoind-node"},
		},
		{
			name:   "slug equals cr name is not duplicated",
			title:  "Hosts Overview",
			crName: "hosts-overview",
			want:   []string{"hosts-overview", "Hosts Overview"},
		},
		{
			name:   "no title falls back to cr name",
			title:  "",
			crName: "something",
			want:   []string{"something"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DashboardNameCandidates(tt.title, tt.crName)
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestClient_FindDashboardV2ByName_MultipleCandidates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"data": map[string]interface{}{
				"total": 1,
				"dashboards": []map[string]interface{}{
					{"id": "id-slug", "name": "coredns-monitoring"},
				},
			},
		})
	}))
	defer server.Close()

	client := NewClient(Config{BaseURL: server.URL, APIKey: "test-key"})

	// The slug must match even though the title and CR name do not.
	got, err := client.FindDashboardV2ByName(context.Background(),
		DashboardNameCandidates("CoreDNS Monitoring", "coredns-monitoring")...)
	if err != nil {
		t.Fatalf("FindDashboardV2ByName failed: %v", err)
	}
	if got == nil || got.ID != "id-slug" {
		t.Fatalf("Expected to adopt id-slug via the slug candidate, got %+v", got)
	}
}
