package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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

	if code := send(http.MethodDelete, "/override/constrain/missing", account1); code != http.StatusNotFound {
		t.Errorf("expected 404 for an unknown flag, got %d", code)
	}
	if code := send(http.MethodDelete, "/override/constrain/feature-0000", `{"unknown":true}`); code != http.StatusBadRequest {
		t.Errorf("expected 400 for an invalid body, got %d", code)
	}
}
