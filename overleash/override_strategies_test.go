package overleash

import (
	"testing"

	"github.com/Iandenh/overleash/config"
)

// compiledFeature applies the overrides to a single upstream feature and returns
// the feature as Overleash serves it.
func compiledFeature(t *testing.T, upstream Feature, rules ...OverrideConstraint) Feature {
	t.Helper()

	o := NewOverleash(&config.Config{Token: "*:dev.test", Storage: "null", Reload: "0"})
	fe := o.ActiveFeatureEnvironment()
	fe.featureFile = FeatureFile{Version: 1, Features: FeatureFlags{upstream}}
	o.overrides = map[string]*Override{
		upstream.Name: {FeatureFlag: upstream.Name, Enabled: true, Constraints: rules},
	}

	return fe.featureFileWithOverwrites(o).Features[0]
}

func rule(enabled bool, accountId string) OverrideConstraint {
	return OverrideConstraint{Enabled: enabled, Constraint: accountConstraint(accountId)}
}

func TestDisabledRuleOnDisabledFlagKeepsItDisabled(t *testing.T) {
	f := compiledFeature(t,
		Feature{Name: "f", Enabled: false, Strategies: []Strategy{{Name: "default"}}},
		rule(false, "1"),
	)

	if f.Enabled {
		t.Errorf("expected the flag to stay disabled, got enabled with strategies %+v", f.Strategies)
	}
}

func TestEnabledAndDisabledRulesOnDisabledFlag(t *testing.T) {
	f := compiledFeature(t,
		Feature{Name: "f", Enabled: false, Strategies: []Strategy{{Name: "default"}}},
		rule(true, "3"),
		rule(false, "1"),
	)

	if !f.Enabled || len(f.Strategies) != 1 {
		t.Fatalf("expected the flag enabled with only the rule's strategy, got enabled=%t strategies=%+v", f.Enabled, f.Strategies)
	}
	if got := f.Strategies[0].Constraints; len(got) != 1 || got[0].Values[0] != "3" || got[0].Inverted {
		t.Errorf("expected the strategy to match account 3 only, got %+v", got)
	}
}

func TestDisabledRuleOnEnabledFlagWithoutStrategies(t *testing.T) {
	f := compiledFeature(t,
		Feature{Name: "f", Enabled: true, Strategies: []Strategy{}},
		rule(false, "1"),
	)

	if !f.Enabled || len(f.Strategies) != 1 {
		t.Fatalf("expected the flag enabled with one strategy, got enabled=%t strategies=%+v", f.Enabled, f.Strategies)
	}
	if got := f.Strategies[0].Constraints; len(got) != 1 || got[0].Values[0] != "1" || !got[0].Inverted {
		t.Errorf("expected the strategy to exclude account 1, got %+v", got)
	}
}

func TestDisabledRuleOnEnabledFlagDoesNotChangeUpstreamStrategy(t *testing.T) {
	upstream := Feature{Name: "f", Enabled: true, Strategies: []Strategy{{Name: "default"}}}

	f := compiledFeature(t, upstream, rule(false, "1"))

	if !f.Enabled || len(f.Strategies) != 1 || len(f.Strategies[0].Constraints) != 1 || !f.Strategies[0].Constraints[0].Inverted {
		t.Fatalf("expected the upstream strategy with an inverted constraint, got enabled=%t strategies=%+v", f.Enabled, f.Strategies)
	}
	if len(upstream.Strategies[0].Constraints) != 0 {
		t.Errorf("expected the upstream strategy to be left unchanged, got %+v", upstream.Strategies[0].Constraints)
	}
}

func TestEnabledRuleOnEnabledFlagWithoutStrategiesKeepsItOnForEveryone(t *testing.T) {
	f := compiledFeature(t,
		Feature{Name: "f", Enabled: true, Strategies: []Strategy{}},
		rule(true, "3"),
	)

	if !f.Enabled || len(f.Strategies) != 2 || len(f.Strategies[0].Constraints) != 0 {
		t.Errorf("expected an unconstrained strategy next to the rule's, got enabled=%t strategies=%+v", f.Enabled, f.Strategies)
	}
}
