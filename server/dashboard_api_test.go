package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Iandenh/overleash/config"
	"github.com/Iandenh/overleash/overleash"
)

func TestOverrideConstraintEndpointsAddAndRemoveOneAccountRule(t *testing.T) {
	o := newFeatureContext(1)
	mux := http.NewServeMux()
	New(o, t.Context()).registerDashboardApi(mux)

	send := func(method, path, body string) int {
		t.Helper()
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
		return recorder.Code
	}

	account1 := `{"contextName":"accountId","operator":"IN","values":["1"]}`
	account2 := `{"contextName":"accountId","operator":"IN","values":["2"]}`

	for _, body := range []string{account1, account1, account2} {
		if code := send(http.MethodPost, "/override/constrain/feature-0000/true", body); code != http.StatusOK {
			t.Fatalf("POST returned %d", code)
		}
	}

	if got := len(o.GetOverride("feature-0000").Constraints); got != 2 {
		t.Fatalf("expected 2 rules after posting account 1 twice, got %d", got)
	}

	for range 2 {
		if code := send(http.MethodDelete, "/override/constrain/feature-0000", account1); code != http.StatusOK {
			t.Fatalf("DELETE returned %d", code)
		}
	}

	constraints := o.GetOverride("feature-0000").Constraints
	if len(constraints) != 1 || constraints[0].Constraint.Values[0] != "2" {
		t.Fatalf("expected only the rule for account 2 to remain, got %+v", constraints)
	}

	if code := send(http.MethodDelete, "/override/constrain/missing", account1); code != http.StatusOK {
		t.Errorf("expected 200 for an unknown flag with no override, got %d", code)
	}
	if code := send(http.MethodDelete, "/override/constrain/feature-0000", `{"unknown":true}`); code != http.StatusBadRequest {
		t.Errorf("expected 400 for an invalid body, got %d", code)
	}
}

func TestPutOverrideConstraintCreatesAndUpdatesOneRule(t *testing.T) {
	o := newFeatureContext(1)
	mux := http.NewServeMux()
	New(o, t.Context()).registerDashboardApi(mux)

	for _, body := range []string{
		`{"enabled":true,"constraint":{"contextName":"accountId","operator":"IN","values":["1"]}}`,
		`{"enabled":true,"constraint":{"contextName":"accountId","operator":"IN","values":["2"]}}`,
		`{"enabled":false,"constraint":{"contextName":"accountId","operator":"IN","values":["1"]}}`,
		`{"enabled":false,"constraint":{"contextName":"accountId","operator":"IN","values":["1"]}}`,
	} {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, "/override/constrain/feature-0000", strings.NewReader(body)))
		if recorder.Code != http.StatusOK {
			t.Fatalf("PUT returned %d for %s", recorder.Code, body)
		}
	}

	override := o.GetOverride("feature-0000")
	if override == nil {
		t.Fatal("PUT did not create an override")
	}
	rules := override.Constraints
	if len(rules) != 2 || rules[0].Enabled || !rules[1].Enabled ||
		len(rules[0].Constraint.Values) != 1 || rules[0].Constraint.Values[0] != "1" ||
		len(rules[1].Constraint.Values) != 1 || rules[1].Constraint.Values[0] != "2" {
		t.Fatalf("expected a disabled rule for account 1 and an enabled rule for account 2, got %+v", rules)
	}
}

func TestPutOverrideConstraintRejectsInvalidRequests(t *testing.T) {
	o := newFeatureContext(1)
	mux := http.NewServeMux()
	New(o, t.Context()).registerDashboardApi(mux)

	const valid = `{"enabled":false,"constraint":{"contextName":"accountId","operator":"IN","values":["1"]}}`
	for _, tt := range []struct {
		name, key, body string
		status          int
	}{
		{"missing flag", "missing", valid, http.StatusNotFound},
		{"missing enabled", "feature-0000", `{"constraint":{"contextName":"accountId","operator":"IN","values":["1"]}}`, http.StatusBadRequest},
		{"missing constraint", "feature-0000", `{"enabled":false}`, http.StatusBadRequest},
		{"unknown field", "feature-0000", `{"enabled":true,"constraint":{"unknown":true}}`, http.StatusBadRequest},
		{"trailing JSON", "feature-0000", valid + `{}`, http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, "/override/constrain/"+tt.key, strings.NewReader(tt.body)))
			if recorder.Code != tt.status {
				t.Errorf("PUT returned %d, want %d", recorder.Code, tt.status)
			}
		})
	}
	if o.GetOverride("feature-0000") != nil || o.GetOverride("missing") != nil {
		t.Error("invalid PUT requests must not create overrides")
	}
}

func TestDeleteOverrideConstraintAfterFlagDisappears(t *testing.T) {
	o := newFeatureContext(1)
	mux := http.NewServeMux()
	New(o, t.Context()).registerDashboardApi(mux)

	const body = `{"contextName":"accountId","operator":"IN","values":["1"]}`
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/override/constrain/feature-0000/true", strings.NewReader(body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST returned %d", recorder.Code)
	}

	o.LoadFeatureFile(overleash.FeatureFile{Version: 2})
	for range 2 {
		recorder = httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/override/constrain/feature-0000", strings.NewReader(body)))
		if recorder.Code != http.StatusOK {
			t.Errorf("DELETE returned %d, want 200", recorder.Code)
		}
	}
	if o.GetOverride("feature-0000") != nil {
		t.Error("DELETE left an override for the absent flag")
	}
}

func TestDeleteOverrideConstraintRetriesFailedWrite(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	o := overleash.NewOverleash(&config.Config{Token: "*:dev.test", Storage: "file", Reload: "0"})
	o.LoadFeatureFile(overleash.FeatureFile{Version: 2, Features: overleash.FeatureFlags{{Name: "flag"}}})
	mux := http.NewServeMux()
	New(o, t.Context()).registerDashboardApi(mux)

	const body = `{"contextName":"accountId","operator":"IN","values":["1"]}`
	send := func(method, path string) int {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
		return recorder.Code
	}
	if code := send(http.MethodPost, "/override/constrain/flag/true"); code != http.StatusOK {
		t.Fatalf("POST returned %d", code)
	}

	path := filepath.Join(dir, "overleash", "overrides.json")
	backup := path + ".bak"
	if err := os.Rename(path, backup); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}

	if code := send(http.MethodPost, "/override/constrain/flag/true"); code != http.StatusOK {
		t.Errorf("identical POST returned %d with storage unavailable, want 200", code)
	}
	if code := send(http.MethodPost, "/override/constrain/flag/false"); code != http.StatusInternalServerError {
		t.Errorf("POST returned %d on write failure, want 500", code)
	}
	if override := o.GetOverride("flag"); override == nil || !override.Constraints[0].Enabled {
		t.Error("failed POST changed the in-memory override")
	}

	if code := send(http.MethodDelete, "/override/constrain/flag"); code != http.StatusInternalServerError {
		t.Errorf("DELETE returned %d on write failure, want 500", code)
	}
	if o.GetOverride("flag") == nil {
		t.Error("failed DELETE changed the in-memory override")
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(backup, path); err != nil {
		t.Fatal(err)
	}
	if code := send(http.MethodDelete, "/override/constrain/flag"); code != http.StatusOK {
		t.Errorf("retried DELETE returned %d, want 200", code)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{}" || o.GetOverride("flag") != nil {
		t.Errorf("retry did not remove the override from memory and storage: %s", data)
	}
}
