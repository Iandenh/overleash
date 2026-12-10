package overleash

import "testing"

func TestConstraintEqualComparesValueByContent(t *testing.T) {
	first, second, other := "1.0.0", "1.0.0", "2.0.0"

	a := Constraint{ContextName: "version", Operator: "SEMVER_EQ", Value: &first}

	if !a.Equal(Constraint{ContextName: "version", Operator: "SEMVER_EQ", Value: &second}) {
		t.Error("expected constraints with equal values at different addresses to be equal")
	}
	if a.Equal(Constraint{ContextName: "version", Operator: "SEMVER_EQ", Value: &other}) {
		t.Error("expected constraints with different values to differ")
	}
	if a.Equal(Constraint{ContextName: "version", Operator: "SEMVER_EQ"}) {
		t.Error("expected a nil value to differ from a set value")
	}
}
