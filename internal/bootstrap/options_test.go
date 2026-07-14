package bootstrap

import "testing"

func TestParseOptions(t *testing.T) {
	t.Run("selects development with debug false", func(t *testing.T) {
		opt, err := ParseOptions([]string{"-dev"})
		if err != nil {
			t.Fatalf("ParseOptions() unexpected error: %v", err)
		}

		if opt.Debug {
			t.Errorf("Debug = true, want false")
		}
		if opt.Environment != EnvDevelopment || opt.EnvFile != ".env.dev" {
			t.Errorf("profile = (%q, %q), want (%q, %q)", opt.Environment, opt.EnvFile, EnvDevelopment, ".env.dev")
		}
	})

	t.Run("enables debug when flag is present", func(t *testing.T) {
		opt, err := ParseOptions([]string{"-dev", "-debug"})
		if err != nil {
			t.Fatalf("ParseOptions() unexpected error: %v", err)
		}

		if !opt.Debug {
			t.Errorf("Debug = false, want true")
		}
	})

	t.Run("returns error for unknown flag", func(t *testing.T) {
		if _, err := ParseOptions([]string{"--unknown"}); err == nil {
			t.Error("ParseOptions() expected error for unknown flag, got nil")
		}
	})

	t.Run("requires one environment", func(t *testing.T) {
		if _, err := ParseOptions(nil); err == nil {
			t.Error("ParseOptions() expected error when environment is missing")
		}
	})

	t.Run("rejects multiple environments", func(t *testing.T) {
		if _, err := ParseOptions([]string{"-dev", "-prod"}); err == nil {
			t.Error("ParseOptions() expected error for multiple environments")
		}
	})
}
