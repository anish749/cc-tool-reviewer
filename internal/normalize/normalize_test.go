package normalize

import "testing"

func TestCommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"strip -C", []string{"git", "-C", "/foo", "log", "--oneline"}, "git log --oneline"},
		{"strip --no-pager", []string{"git", "--no-pager", "diff", "HEAD"}, "git diff HEAD"},
		{"strip -c with = value", []string{"git", "-c", "core.pager=cat", "status"}, "git status"},
		{"strip -c with space value", []string{"git", "-c", "core.pager", "status"}, "git status"},
		{"multiple flags", []string{"git", "-C", "/foo", "-c", "x=y", "--no-pager", "log"}, "git log"},
		{"no global flags", []string{"git", "log", "--oneline"}, "git log --oneline"},
		{"bare git", []string{"git"}, "git"},
		{"prefix flag --git-dir=", []string{"git", "--git-dir=/foo", "status"}, "git status"},
		{"space flag --work-tree", []string{"git", "--work-tree", "/foo", "status"}, "git status"},
		{"--bare standalone", []string{"git", "--bare", "init"}, "git init"},
		{"-P standalone", []string{"git", "-P", "log"}, "git log"},
		{"no normalizer", []string{"echo", "hello"}, "echo hello"},
		{"only flags no subcommand", []string{"git", "-C", "/foo", "--no-pager"}, "git"},
		{"preserves subcommand args", []string{"git", "-C", "/foo", "log", "--all", "--since=2026-01-01", "--oneline"}, "git log --all --since=2026-01-01 --oneline"},
		{"empty args", []string{}, ""},
		{"npx strip --no-install", []string{"npx", "--no-install", "tsc", "--noEmit", "-p", "."}, "npx tsc --noEmit -p ."},
		{"npx strip -y", []string{"npx", "-y", "prettier", "--write", "a.ts"}, "npx prettier --write a.ts"},
		{"npx no flags", []string{"npx", "tsc"}, "npx tsc"},
		{"npx keeps --package", []string{"npx", "--package", "evil", "tsc"}, "npx --package evil tsc"},
		{"bare npx", []string{"npx"}, "npx"},
		{"timeout drops duration", []string{"timeout", "5", "ls", "-la"}, "ls -la"},
		{"timeout -k and -s", []string{"timeout", "-k", "2", "-s", "KILL", "10s", "make", "test"}, "make test"},
		{"timeout joined short flags", []string{"timeout", "-k2", "-sKILL", "10s", "make"}, "make"},
		{"timeout long flags", []string{"timeout", "--kill-after=2", "--signal", "TERM", "--preserve-status", "--foreground", "1m", "make"}, "make"},
		{"timeout then git normalizer", []string{"timeout", "30", "git", "-C", "/foo", "status"}, "git status"},
		{"timeout unknown flag kept", []string{"timeout", "--bogus", "5", "ls"}, "timeout --bogus 5 ls"},
		{"timeout without command kept", []string{"timeout", "5"}, "timeout 5"},
		{"bare timeout", []string{"timeout"}, "timeout"},
		{"time command", []string{"time", "-p", "ls"}, "ls"},
		{"time -o kept", []string{"time", "-o", "out.txt", "ls"}, "time -o out.txt ls"},
		{"nested wrappers", []string{"timeout", "5", "time", "go", "test"}, "go test"},
		{"bare time", []string{"time"}, "time"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Command(tc.args)
			if got != tc.want {
				t.Errorf("Command(%v) = %q, want %q", tc.args, got, tc.want)
			}
		})
	}
}
