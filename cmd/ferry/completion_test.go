package main

import (
	"strings"
	"testing"
)

func TestCompletionScripts(t *testing.T) {
	tests := []struct {
		shell string
		want  []string
	}{
		{
			shell: "bash",
			want: []string{
				"complete -F _ferry ferry",
				"hash-password",
				"download",
				"self-update",
				"--no-mirror",
				"bash zsh fish",
			},
		},
		{
			shell: "zsh",
			want: []string{
				"#compdef ferry",
				"compdef _ferry ferry",
				"hash-password",
				"--passphrase",
				"_values 'shell' bash zsh fish",
			},
		},
		{
			shell: "fish",
			want: []string{
				"complete -c ferry",
				"__fish_use_subcommand",
				"__fish_seen_subcommand_from download",
				"-l no-mirror",
				"bash zsh fish",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.shell, func(t *testing.T) {
			script, err := completionScript(tt.shell)
			if err != nil {
				t.Fatalf("completionScript(%q): %v", tt.shell, err)
			}
			for _, want := range tt.want {
				if !strings.Contains(script, want) {
					t.Errorf("script for %s is missing %q", tt.shell, want)
				}
			}
		})
	}
}

func TestCompletionScriptRejectsUnknownShell(t *testing.T) {
	if _, err := completionScript("powershell"); err == nil {
		t.Fatal("expected an error for an unsupported shell")
	}
}

func TestValueFlagNamesExcludesDir(t *testing.T) {
	names := valueFlagNames()
	for _, name := range names {
		if name == "--dir" {
			t.Fatal("--dir should use directory completion, not plain value completion")
		}
	}
	found := false
	for _, name := range names {
		if name == "--passphrase" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected --passphrase in value flag names")
	}
}
