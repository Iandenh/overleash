package overleash

import (
	"testing"

	"github.com/Iandenh/overleash/config"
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

func TestDeleteOverrideConstraintRemovesOnlyMatchingRule(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverrideConstraint("feature1", true, accountConstraint("1"))
	o.AddOverrideConstraint("feature1", true, accountConstraint("2"))

	if !o.DeleteOverrideConstraint("feature1", accountConstraint("1")) {
		t.Fatal("expected the rule to be removed")
	}

	constraints := o.GetOverride("feature1").Constraints
	if len(constraints) != 1 || constraints[0].Constraint.Values[0] != "2" {
		t.Fatalf("expected only the rule for account 2 to remain, got %+v", constraints)
	}
}

func TestDeleteOverrideConstraintRemovesOverrideWhenLastRuleGoes(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverrideConstraint("feature1", true, accountConstraint("1"))
	o.DeleteOverrideConstraint("feature1", accountConstraint("1"))

	if exists, _ := o.HasOverride("feature1"); exists {
		t.Error("expected the override to be removed with its last rule")
	}
}

func TestDeleteOverrideConstraintLeavesGlobalOverride(t *testing.T) {
	o := newOverrideConstraintContext(t)

	o.AddOverride("feature1", true)

	if o.DeleteOverrideConstraint("feature1", accountConstraint("1")) {
		t.Error("expected nothing to be removed from a global override")
	}
	if exists, _ := o.HasOverride("feature1"); !exists {
		t.Error("expected the global override to remain")
	}
}

func TestDeleteOverrideConstraintWithoutOverride(t *testing.T) {
	o := newOverrideConstraintContext(t)

	if o.DeleteOverrideConstraint("feature1", accountConstraint("1")) {
		t.Error("expected nothing to be removed")
	}
}
