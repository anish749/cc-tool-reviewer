package main

import (
	"testing"
)

func cmdTexts(cmds []ParsedCommand) []string {
	var out []string
	for _, c := range cmds {
		out = append(out, c.Text)
	}
	return out
}

func equalTexts(a []string, b []ParsedCommand) bool {
	texts := cmdTexts(b)
	if len(a) != len(texts) {
		return false
	}
	for i := range a {
		if a[i] != texts[i] {
			return false
		}
	}
	return true
}

func TestCollectAllCommands_CommentThenCurl(t *testing.T) {
	cmd := "# fetch recent items\ncurl -s 'http://example.com' -d '{\"limit\":5}'"
	got := CollectAllCommands(cmd)
	want := []string{"curl -s 'http://example.com' -d '{\"limit\":5}'"}
	if !equalTexts(want, got) {
		t.Errorf("CollectAllCommands(%q)\n  got  %v\n  want %v", cmd, cmdTexts(got), want)
	}
}

func TestCollectAllCommands_TimeKeyword(t *testing.T) {
	tests := []struct {
		cmd  string
		want []string
	}{
		{"time ls -la", []string{"ls -la"}},
		{"time -p ls", []string{"ls"}},
		{"time ls | grep x", []string{"ls", "grep x"}},
		{"time (ls; pwd)", []string{"ls", "pwd"}},
		{"time echo $(whoami)", []string{"echo $(whoami)", "whoami"}},
		{"time", nil},
	}
	for _, tc := range tests {
		t.Run(tc.cmd, func(t *testing.T) {
			got := CollectAllCommands(tc.cmd)
			if !equalTexts(tc.want, got) {
				t.Errorf("CollectAllCommands(%q)\n  got  %v\n  want %v", tc.cmd, cmdTexts(got), tc.want)
			}
		})
	}
}

func TestCollectAllCommands(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
		want []string
	}{
		{
			"simple command",
			"echo hello",
			[]string{"echo hello"},
		},
		{
			"compound &&",
			"git add . && git commit -m 'msg'",
			[]string{"git add .", "git commit -m 'msg'"},
		},
		{
			"compound semicolon",
			"cd /tmp; ls -la",
			[]string{"cd /tmp", "ls -la"},
		},
		{
			"compound newline",
			"echo hello\necho world",
			[]string{"echo hello", "echo world"},
		},
		{
			"three chained git commands",
			"git add . && git commit -m 'fix' && git push",
			[]string{"git add .", "git commit -m 'fix'", "git push"},
		},
		{
			"pipe splits into both sides",
			"curl https://example.com | jq .",
			[]string{"curl https://example.com", "jq ."},
		},
		{
			"simple subshell",
			"echo $(whoami)",
			[]string{"echo $(whoami)", "whoami"},
		},
		{
			"nested subshell",
			"echo $(echo $(date))",
			[]string{"echo $(echo $(date))", "echo $(date)", "date"},
		},
		{
			"compound + subshell",
			"git add . && echo $(date)",
			[]string{"git add .", "echo $(date)", "date"},
		},
		{
			"compound inside subshell",
			"echo $(git status && date)",
			[]string{"echo $(git status && date)", "git status", "date"},
		},
		{
			"backtick subshell",
			"echo `date`",
			[]string{"echo `date`", "date"},
		},
		{
			"subshell in single quotes (not collected)",
			"echo '$(date)'",
			[]string{"echo '$(date)'"},
		},
		{
			"multiple subshells",
			"echo $(whoami) $(date)",
			[]string{"echo $(whoami) $(date)", "whoami", "date"},
		},
		// --- Control-flow constructs ---
		{
			"for loop",
			"for f in *.go; do echo $f; done",
			[]string{"echo $f"},
		},
		{
			"for loop with subshell",
			"for svc in a b; do result=$(curl -s http://example.com); echo $result; done",
			[]string{"curl -s http://example.com", "echo $result"},
		},
		{
			"for loop with if inside",
			`for svc in a b; do
        result=$(curl -s "http://example.com" 2>/dev/null)
        count=$(echo "$result" | python3 -c "import json,sys; print('ok')" 2>/dev/null)
        if [ "$count" != "0" ]; then
          echo "$svc: $count hits"
        fi
      done`,
			[]string{
				`curl -s "http://example.com"`,
				`echo "$result"`,
				`python3 -c "import json,sys; print('ok')"`,
				`[ "$count" != "0" ]`,
				`echo "$svc: $count hits"`,
			},
		},
		{
			"if-else",
			`if [ -f go.mod ]; then echo found; else echo missing; fi`,
			[]string{"[ -f go.mod ]", "echo found", "echo missing"},
		},
		{
			"if-elif-else",
			`if [ "$x" = "a" ]; then echo a; elif [ "$x" = "b" ]; then echo b; else echo other; fi`,
			[]string{`[ "$x" = "a" ]`, "echo a", `[ "$x" = "b" ]`, "echo b", "echo other"},
		},
		{
			"while loop",
			"while true; do echo waiting; sleep 1; done",
			[]string{"true", "echo waiting", "sleep 1"},
		},
		{
			"case statement",
			`case "$1" in start) echo starting;; stop) echo stopping;; esac`,
			[]string{"echo starting", "echo stopping"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CollectAllCommands(tc.cmd)
			if !equalTexts(tc.want, got) {
				t.Errorf("CollectAllCommands(%q)\n  got  %v\n  want %v", tc.cmd, cmdTexts(got), tc.want)
			}
		})
	}
}

func TestCollectAllCommands_ParsedArgs(t *testing.T) {
	tests := []struct {
		name     string
		cmd      string
		wantArgs [][]string // expected Args for each ParsedCommand
	}{
		{
			"simple command args",
			"echo hello world",
			[][]string{{"echo", "hello", "world"}},
		},
		{
			"git with -C flag",
			"git -C /foo log --oneline",
			[][]string{{"git", "-C", "/foo", "log", "--oneline"}},
		},
		{
			"compound preserves args",
			"git status; echo done",
			[][]string{{"git", "status"}, {"echo", "done"}},
		},
		{
			"for loop inner args",
			"for d in a b; do echo $d; done",
			[][]string{{"echo", "$d"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CollectAllCommands(tc.cmd)
			if len(got) != len(tc.wantArgs) {
				t.Fatalf("got %d commands, want %d: %v", len(got), len(tc.wantArgs), cmdTexts(got))
			}
			for i, cmd := range got {
				if len(cmd.Args) != len(tc.wantArgs[i]) {
					t.Errorf("cmd[%d] args = %v, want %v", i, cmd.Args, tc.wantArgs[i])
					continue
				}
				for j := range cmd.Args {
					if cmd.Args[j] != tc.wantArgs[i][j] {
						t.Errorf("cmd[%d].Args[%d] = %q, want %q", i, j, cmd.Args[j], tc.wantArgs[i][j])
					}
				}
			}
		})
	}
}

func TestCollectAllCommands_ControlFlowBuiltins(t *testing.T) {
	cmd := "while true; do work; break; done; for i in a; do continue 2; done"
	got := CollectAllCommands(cmd)
	want := []string{"true", "work"}
	if !equalTexts(want, got) {
		t.Errorf("CollectAllCommands(%q)\n  got  %v\n  want %v", cmd, cmdTexts(got), want)
	}
}

func TestCollectAllCommands_BreakSubstStillCollected(t *testing.T) {
	cmd := "for i in a; do break $(evil); done"
	got := CollectAllCommands(cmd)
	want := []string{"evil"}
	if !equalTexts(want, got) {
		t.Errorf("CollectAllCommands(%q)\n  got  %v\n  want %v", cmd, cmdTexts(got), want)
	}
}
