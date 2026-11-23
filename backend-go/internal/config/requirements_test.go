package config

import "testing"

func TestRequirementsLimitsDefaultOffAndCanBeEnabled(t *testing.T) {
	setAPIEnvironment(t)
	unsetEnvironment(t, "REQUIREMENTS_LIMITS_ENABLED")
	cfg, err := LoadAPI()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Generation.Requirements.Policy().UnlimitedCollection {
		t.Fatal("default collection is bounded")
	}
	t.Setenv("REQUIREMENTS_LIMITS_ENABLED", "true")
	t.Setenv("REQUIREMENTS_MAX_ANALYSES", "6")
	cfg, err = LoadAPI()
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Generation.Requirements.Policy()
	if p.UnlimitedCollection || p.MaxAgentTurns != 6 {
		t.Fatal("configured limits not applied")
	}
	t.Setenv("REQUIREMENTS_MAX_FORMS", "-1")
	if _, err := LoadAPI(); err == nil {
		t.Fatal("negative active limit accepted")
	}
	t.Setenv("REQUIREMENTS_LIMITS_ENABLED", "invalid")
	if _, err := LoadAPI(); err == nil {
		t.Fatal("invalid limit switch accepted")
	}
}
