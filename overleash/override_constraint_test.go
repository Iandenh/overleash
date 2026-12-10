package overleash

import (
	"errors"
	"testing"

	"github.com/Iandenh/overleash/config"
	"github.com/Iandenh/overleash/internal/storage"
)

func newOverrideConstraintContext(t *testing.T) *OverleashContext {
	t.Helper()

	o := NewOverleash(&config.Config{Token: "*:dev.test", Storage: "null", Reload: "0"})
	o.ActiveFeatureEnvironment().featureFile = FeatureFile{
		Version:  1,
		Features: FeatureFlags{{Name: "feature1", Strategies: []Strategy{{Name: "default"}}}},
	}
	o.store = &fakeStore{}

	return o
}

func accountConstraint(accountId string) Constraint {
	return Constraint{ContextName: "accountId", Operator: OperatorIn, Values: []string{accountId}}
}

func TestAddOverrideConstraintSkipsDuplicateRule(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverrideConstraint("feature1", true, accountConstraint("1"))
	o.AddOverrideConstraint("feature1", true, accountConstraint("1"))

	if got := len(o.GetOverride("feature1").Constraints); got != 1 {
		t.Fatalf("expected 1 rule, got %d", got)
	}
}

func TestAddOverrideConstraintReplacesEnabledOfExistingRule(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverrideConstraint("feature1", true, accountConstraint("1"))
	o.AddOverrideConstraint("feature1", false, accountConstraint("1"))

	constraints := o.GetOverride("feature1").Constraints
	if len(constraints) != 1 || constraints[0].Enabled {
		t.Fatalf("expected a single disabled rule, got %+v", constraints)
	}
}

func TestAddOverrideConstraintCollapsesStoredDuplicates(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		o := newOverrideConstraintContext(t)
		legacy := []byte(`{"feature1":{"featureFlag":"feature1","enabled":true,"isGlobal":false,"constraints":[
			{"enabled":true,"constraint":{"contextName":"accountId","operator":"IN","values":["1"]}},
			{"enabled":true,"constraint":{"contextName":"accountId","operator":"IN","values":["2"]}},
			{"enabled":true,"constraint":{"contextName":"accountId","operator":"IN","values":["1"]}}
		]}}`)
		if err := o.store.Write("overrides.json", legacy); err != nil {
			t.Fatal(err)
		}
		var err error
		o.overrides, err = o.readOverrides()
		if err != nil {
			t.Fatal(err)
		}

		if err := o.AddOverrideConstraint("feature1", enabled, accountConstraint("1")); err != nil {
			t.Fatal(err)
		}

		saved, err := o.readOverrides()
		if err != nil {
			t.Fatal(err)
		}
		rules := saved["feature1"].Constraints
		if len(rules) != 2 || rules[0].Enabled != enabled || !rules[0].Constraint.Equal(accountConstraint("1")) ||
			!rules[1].Enabled || !rules[1].Constraint.Equal(accountConstraint("2")) {
			t.Errorf("POST enabled=%t: expected one updated rule and one unchanged rule, got %+v", enabled, rules)
		}
	}
}

func TestDeleteOverrideConstraintRemovesOnlyMatchingRule(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverrideConstraint("feature1", true, accountConstraint("1"))
	o.AddOverrideConstraint("feature1", true, accountConstraint("2"))

	if removed, err := o.DeleteOverrideConstraint("feature1", accountConstraint("1")); err != nil || !removed {
		t.Fatalf("expected the rule to be removed, got removed=%t, err=%v", removed, err)
	}

	constraints := o.GetOverride("feature1").Constraints
	if len(constraints) != 1 || constraints[0].Constraint.Values[0] != "2" {
		t.Fatalf("expected only the rule for account 2 to remain, got %+v", constraints)
	}
}

func TestDeleteOverrideConstraintRemovesOverrideWhenLastRuleGoes(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverrideConstraint("feature1", true, accountConstraint("1"))
	if _, err := o.DeleteOverrideConstraint("feature1", accountConstraint("1")); err != nil {
		t.Fatal(err)
	}

	if exists, _ := o.HasOverride("feature1"); exists {
		t.Error("expected the override to be removed with its last rule")
	}
}

func TestDeleteOverrideConstraintLeavesGlobalOverride(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverride("feature1", true)

	if removed, err := o.DeleteOverrideConstraint("feature1", accountConstraint("1")); err != nil || removed {
		t.Errorf("expected no change to the global override, got removed=%t, err=%v", removed, err)
	}
	if exists, _ := o.HasOverride("feature1"); !exists {
		t.Error("expected the global override to remain")
	}
}

func TestDeleteOverrideConstraintWithoutOverride(t *testing.T) {
	o := newOverrideConstraintContext(t)

	if removed, err := o.DeleteOverrideConstraint("feature1", accountConstraint("1")); err != nil || removed {
		t.Errorf("expected nothing to be removed, got removed=%t, err=%v", removed, err)
	}
}

// errorStore reports err on every write. With stored set it keeps the data,
// as a store does when it saved the data but failed to notify other instances.
type errorStore struct {
	fakeStore
	err    error
	stored bool
}

func (s *errorStore) Write(filename string, data []byte) error {
	if s.stored {
		s.fakeStore.Write(filename, data)
	}
	return s.err
}

func TestOverrideConstraintMatchingIgnoresValueOrder(t *testing.T) {
	o := newOverrideConstraintContext(t)
	ordered := Constraint{ContextName: "accountId", Operator: OperatorIn, Values: []string{"1", "2"}}
	reordered := Constraint{ContextName: "accountId", Operator: OperatorIn, Values: []string{"2", "1", "2"}}

	o.AddOverrideConstraint("feature1", true, ordered)
	o.AddOverrideConstraint("feature1", false, reordered)

	constraints := o.GetOverride("feature1").Constraints
	if len(constraints) != 1 || constraints[0].Enabled {
		t.Fatalf("expected the reordered POST to update the one rule, got %+v", constraints)
	}

	if removed, err := o.DeleteOverrideConstraint("feature1", reordered); err != nil || !removed {
		t.Fatalf("expected the reordered DELETE to remove the rule, got removed=%t, err=%v", removed, err)
	}
}

func TestGlobalOverrideFailedWriteKeepsOverrides(t *testing.T) {
	o := newOverrideConstraintContext(t)
	o.AddOverride("feature1", true)
	o.store = &errorStore{err: errors.New("read-only file system")}

	if err := o.AddOverride("feature1", false); err == nil {
		t.Error("expected AddOverride to report the failed write")
	}
	if err := o.DeleteOverride("feature1"); err == nil {
		t.Error("expected DeleteOverride to report the failed write")
	}
	if err := o.DeleteAllOverride(); err == nil {
		t.Error("expected DeleteAllOverride to report the failed write")
	}

	if override := o.GetOverride("feature1"); override == nil || !override.Enabled {
		t.Errorf("expected the failed writes to leave the override unchanged, got %+v", override)
	}
}

func TestOverrideAppliedWhenOnlyPublishFails(t *testing.T) {
	o := newOverrideConstraintContext(t)
	o.store = &errorStore{err: &storage.PublishError{Err: errors.New("connection reset")}, stored: true}

	if err := o.AddOverrideConstraint("feature1", true, accountConstraint("1")); err != nil {
		t.Fatalf("expected a stored override to count as saved, got %v", err)
	}
	if o.GetOverride("feature1") == nil {
		t.Fatal("expected the stored override to be applied in memory")
	}

	if removed, err := o.DeleteOverrideConstraint("feature1", accountConstraint("1")); err != nil || !removed {
		t.Fatalf("expected the stored removal to count as saved, got removed=%t, err=%v", removed, err)
	}
	if o.GetOverride("feature1") != nil {
		t.Error("expected the stored removal to be applied in memory")
	}
}
