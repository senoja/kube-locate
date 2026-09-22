package config

import "testing"

func TestParseNoArguments(t *testing.T) {
	opt, err := Parse(nil)
	if err != nil {
		t.Fatalf("Parse(nil) returned an error: %v", err)
	}

	if opt.Mode != Interactive {
		t.Errorf("Mode = %v, want Interactive when no arguments are given", opt.Mode)
	}
	if opt.Arg1 != "" || opt.Arg2 != "" {
		t.Errorf("Arg1, Arg2 = %q, %q, want both empty", opt.Arg1, opt.Arg2)
	}
}

func TestParseHelpFlag(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		if _, err := Parse([]string{flag}); err == nil {
			t.Errorf("Parse([%q]) did not return an error", flag)
		}
	}
}

func TestParseContextAndNamespace(t *testing.T) {
	opt, err := Parse([]string{"context", "namespace"})
	if err != nil {
		t.Fatalf("Parse returned an error: %v", err)
	}

	if opt.Arg1 != "context" {
		t.Errorf("Arg1 = %q, want %q", opt.Arg1, "context")
	}
	if opt.Arg2 != "namespace" {
		t.Errorf("Arg2 = %q, want %q", opt.Arg2, "namespace")
	}
	if opt.Mode != Normal {
		t.Errorf("Mode = %v, want Normal when arguments are given", opt.Mode)
	}
}

func TestParseSingleArgument(t *testing.T) {
	opt, err := Parse([]string{"context"})
	if err != nil {
		t.Fatalf("Parse returned an error: %v", err)
	}

	if opt.Arg1 != "context" {
		t.Errorf("Arg1 = %q, want %q", opt.Arg1, "context")
	}
	if opt.Arg2 != "" {
		t.Errorf("Arg2 = %q, want empty", opt.Arg2)
	}
	if opt.Mode != Normal {
		t.Errorf("Mode = %v, want Normal", opt.Mode)
	}
}

func TestParseTooManyArguments(t *testing.T) {
	if _, err := Parse([]string{"context", "namespace", "amistake"}); err == nil {
		t.Error("Parse did not return an error for more than two arguments")
	}
}
