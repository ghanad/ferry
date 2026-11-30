package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// completionFlag describes one command-line flag for shell completion.
type completionFlag struct {
	Name  string // long name without the leading "--"
	Desc  string
	Value string // value placeholder; empty means the flag is boolean
}

// completionCommandSpec describes one ferry subcommand for shell completion.
type completionCommandSpec struct {
	Name string
	Desc string
}

// completionCommands lists every subcommand understood by main(). Keep it in
// sync when adding or removing a command.
var completionCommands = []completionCommandSpec{
	{"version", "print the version"},
	{"hash-password", "read a password and print a bcrypt hash"},
	{"download", "pull an image and extract its files"},
	{"unpack", "verify, decrypt and decompress extracted files"},
	{"check-update", "ask GitHub whether a newer release is available"},
	{"self-update", "download and install the newest release"},
	{"completion", "print a shell completion script"},
	{"help", "show usage"},
}

// completionFlags lists the flags of each subcommand. Commands without an
// entry take no flags.
var completionFlags = map[string][]completionFlag{
	"download": {
		{"dir", "output directory (default: the image tag)", "DIR"},
		{"passphrase", "job passphrase (prompted when needed)", "PASSPHRASE"},
		{"force", "replace an existing output directory", ""},
		{"verify-only", "only verify checksums, do not unpack", ""},
		{"platform", "platform to select from a multi-platform image", "PLATFORM"},
		{"username", "registry username", "USERNAME"},
		{"password", "registry password or token", "PASSWORD"},
		{"insecure", "allow a plain-HTTP registry (local testing only)", ""},
		{"mirror", "registry mirror for Docker Hub pulls", "URL"},
		{"no-mirror", "ignore any configured registry mirror", ""},
	},
	"unpack": {
		{"passphrase", "job passphrase (prompted when needed)", "PASSPHRASE"},
		{"dir", "directory containing the extracted image files", "DIR"},
		{"verify-only", "only verify checksums, do not unpack", ""},
		{"force", "overwrite existing output files", ""},
	},
	"self-update": {
		{"no-restart", "replace the binary but do not restart the service", ""},
		{"force", "reinstall even when this build is not older than the latest release", ""},
	},
}

// completionCommand runs "ferry completion <shell>" and writes the script to
// stdout so it can be redirected into a shell's completion directory.
func completionCommand(args []string) error {
	fs := flag.NewFlagSet("completion", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { printCompletionUsage(fs.Output()) }
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: ferry completion <bash|zsh|fish>")
	}
	script, err := completionScript(fs.Arg(0))
	if err != nil {
		return err
	}
	_, err = io.WriteString(os.Stdout, script)
	return err
}

func printCompletionUsage(w io.Writer) {
	fmt.Fprint(w, `Usage:
  ferry completion <bash|zsh|fish>

Prints a shell completion script to stdout. Install it once, for example:

  ferry completion bash > /etc/bash_completion.d/ferry
  ferry completion zsh  > "${fpath[1]}/_ferry"
  ferry completion fish > ~/.config/fish/completions/ferry.fish
`)
}

func completionScript(shell string) (string, error) {
	switch shell {
	case "bash":
		return bashCompletion(), nil
	case "zsh":
		return zshCompletion(), nil
	case "fish":
		return fishCompletion(), nil
	default:
		return "", fmt.Errorf("unsupported shell %q; use bash, zsh, or fish", shell)
	}
}

func commandNames() string {
	names := make([]string, len(completionCommands))
	for i, cmd := range completionCommands {
		names[i] = cmd.Name
	}
	return strings.Join(names, " ")
}

// bashFlagWords returns the "--flag" words offered for one subcommand.
func bashFlagWords(cmd string) string {
	words := make([]string, 0, len(completionFlags[cmd])+2)
	for _, f := range completionFlags[cmd] {
		words = append(words, "--"+f.Name)
	}
	if len(words) > 0 {
		words = append(words, "-h", "--help")
	}
	return strings.Join(words, " ")
}

// valueFlagNames returns the long names of flags that take a value, excluding
// --dir, which gets directory completion.
func valueFlagNames() []string {
	seen := map[string]bool{}
	var names []string
	for _, flags := range completionFlags {
		for _, f := range flags {
			if f.Value == "" || f.Name == "dir" || seen[f.Name] {
				continue
			}
			seen[f.Name] = true
			names = append(names, "--"+f.Name)
		}
	}
	return names
}

func bashCompletion() string {
	var b strings.Builder
	b.WriteString("# bash completion for ferry\n")
	b.WriteString("# install: ferry completion bash > /etc/bash_completion.d/ferry\n")
	b.WriteString("_ferry() {\n")
	b.WriteString("\tlocal cur prev cmd i flags\n")
	b.WriteString("\tcur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	b.WriteString("\tprev=\"${COMP_WORDS[COMP_CWORD-1]}\"\n")
	b.WriteString("\tcmd=\"\"\n")
	b.WriteString("\tfor ((i = 1; i < COMP_CWORD; i++)); do\n")
	b.WriteString("\t\tcase \"${COMP_WORDS[i]}\" in\n")
	b.WriteString("\t\t\t-*) ;;\n")
	b.WriteString("\t\t\t*) cmd=\"${COMP_WORDS[i]}\"; break ;;\n")
	b.WriteString("\t\tesac\n")
	b.WriteString("\tdone\n")
	b.WriteString("\tif [[ -z \"$cmd\" ]]; then\n")
	b.WriteString("\t\tCOMPREPLY=( $(compgen -W \"" + commandNames() + "\" -- \"$cur\") )\n")
	b.WriteString("\t\treturn 0\n")
	b.WriteString("\tfi\n")
	b.WriteString("\tcase \"$prev\" in\n")
	b.WriteString("\t\t--dir) COMPREPLY=( $(compgen -d -- \"$cur\") ); return 0 ;;\n")
	if names := valueFlagNames(); len(names) > 0 {
		b.WriteString("\t\t" + strings.Join(names, "|") + ") return 0 ;;\n")
	}
	b.WriteString("\tesac\n")
	b.WriteString("\tcase \"$cmd\" in\n")
	for _, cmd := range completionCommands {
		if cmd.Name == "completion" {
			b.WriteString("\t\tcompletion) COMPREPLY=( $(compgen -W \"bash zsh fish\" -- \"$cur\") ); return 0 ;;\n")
			continue
		}
		if flags := bashFlagWords(cmd.Name); flags != "" {
			b.WriteString("\t\t" + cmd.Name + ") flags=\"" + flags + "\" ;;\n")
		}
	}
	b.WriteString("\t\t*) COMPREPLY=(); return 0 ;;\n")
	b.WriteString("\tesac\n")
	b.WriteString("\tCOMPREPLY=( $(compgen -W \"$flags\" -- \"$cur\") )\n")
	b.WriteString("}\n")
	b.WriteString("complete -F _ferry ferry\n")
	return b.String()
}

func zshCompletion() string {
	var b strings.Builder
	b.WriteString("#compdef ferry\n")
	b.WriteString("# install: ferry completion zsh > \"${fpath[1]}/_ferry\"\n")
	b.WriteString("_ferry() {\n")
	b.WriteString("\tlocal -a commands\n")
	b.WriteString("\tcommands=(\n")
	for _, cmd := range completionCommands {
		b.WriteString("\t\t'" + cmd.Name + ":" + cmd.Desc + "'\n")
	}
	b.WriteString("\t)\n")
	b.WriteString("\t_arguments -C \\\n")
	b.WriteString("\t\t'1:command:->command' \\\n")
	b.WriteString("\t\t'*::arg:->args'\n")
	b.WriteString("\tcase $state in\n")
	b.WriteString("\t\tcommand)\n")
	b.WriteString("\t\t\t_describe -t commands 'ferry command' commands\n")
	b.WriteString("\t\t\t;;\n")
	b.WriteString("\t\targs)\n")
	b.WriteString("\t\t\tcase $words[1] in\n")
	for _, cmd := range completionCommands {
		if cmd.Name == "completion" {
			b.WriteString("\t\t\t\tcompletion)\n")
			b.WriteString("\t\t\t\t\t_values 'shell' bash zsh fish\n")
			b.WriteString("\t\t\t\t\t;;\n")
			continue
		}
		flags := completionFlags[cmd.Name]
		if len(flags) == 0 {
			continue
		}
		b.WriteString("\t\t\t\t" + cmd.Name + ")\n")
		b.WriteString("\t\t\t\t\t_arguments \\\n")
		for i, f := range flags {
			line := "\t\t\t\t\t\t'--" + f.Name + "[" + f.Desc + "]"
			if f.Value != "" {
				line += ":" + strings.ToLower(f.Value) + ":"
				if f.Name == "dir" {
					line += "_files -/"
				}
			}
			line += "'"
			if i < len(flags)-1 {
				line += " \\"
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("\t\t\t\t\t;;\n")
	}
	b.WriteString("\t\t\t\tesac\n")
	b.WriteString("\t\t\t;;\n")
	b.WriteString("\tesac\n")
	b.WriteString("}\n")
	b.WriteString("if [ \"$funcstack[1]\" = \"_ferry\" ]; then\n")
	b.WriteString("\t_ferry \"$@\"\n")
	b.WriteString("else\n")
	b.WriteString("\tcompdef _ferry ferry\n")
	b.WriteString("fi\n")
	return b.String()
}

func fishCompletion() string {
	var b strings.Builder
	b.WriteString("# fish completion for ferry\n")
	b.WriteString("# install: ferry completion fish > ~/.config/fish/completions/ferry.fish\n")
	b.WriteString("complete -c ferry -f\n")
	for _, cmd := range completionCommands {
		b.WriteString("complete -c ferry -n '__fish_use_subcommand' -a " + cmd.Name + " -d '" + cmd.Desc + "'\n")
	}
	b.WriteString("complete -c ferry -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish' -d 'shell'\n")
	for _, cmd := range completionCommands {
		for _, f := range completionFlags[cmd.Name] {
			line := "complete -c ferry -n '__fish_seen_subcommand_from " + cmd.Name + "' -l " + f.Name
			if f.Value != "" {
				line += " -r"
				if f.Name == "dir" {
					line += " -F"
				}
			}
			line += " -d '" + f.Desc + "'"
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}
