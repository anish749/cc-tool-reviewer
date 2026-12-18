package normalize

import "strings"

// CommandNormalizer strips global flags that appear between a command
// name and its subcommand, so that prefix-based rule matching works
// regardless of flag position.
//
// For example, git allows global flags before the subcommand:
//
//	git -C /foo --no-pager log --oneline
//
// The normalizer strips -C /foo and --no-pager, producing:
//
//	git log --oneline
type CommandNormalizer struct {
	Command      string
	FlagsWithArg []string // flags that consume the next token: "-C", "-c"
	FlagsNoArg   []string // standalone flags: "--no-pager", "--bare"
	FlagPrefixes []string // flags using = or joined syntax: "--git-dir="
	Operands     int      // wrappers only: positional args before the wrapped command
}

var gitNormalizer = CommandNormalizer{
	Command:      "git",
	FlagsWithArg: []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--super-prefix", "--config-env"},
	FlagsNoArg:   []string{"--no-pager", "--bare", "--no-replace-objects", "--literal-pathspecs", "--glob-pathspecs", "--noglob-pathspecs", "--icase-pathspecs", "--no-optional-locks", "--no-lazy-fetch", "-P", "-p", "--paginate"},
	FlagPrefixes: []string{"--git-dir=", "--work-tree=", "--namespace=", "--super-prefix=", "--config-env="},
}

// Only flags that don't change which package runs. -p/--package and
// --call are deliberately excluded so they never normalize into a match.
var npxNormalizer = CommandNormalizer{
	Command:    "npx",
	FlagsNoArg: []string{"--no-install", "--yes", "-y"},
}

var normalizers = map[string]*CommandNormalizer{
	"git": &gitNormalizer,
	"npx": &npxNormalizer,
}

// Only flags that change how the command is timed or signalled, never
// what it runs. -k/-s also accept a joined value ("-k5", "-sKILL").
var timeoutWrapper = CommandNormalizer{
	Command:      "timeout",
	FlagsWithArg: []string{"-k", "--kill-after", "-s", "--signal"},
	FlagsNoArg:   []string{"-f", "--foreground", "-p", "--preserve-status", "-v", "--verbose"},
	FlagPrefixes: []string{"-k", "--kill-after=", "-s", "--signal="},
	Operands:     1, // DURATION
}

// time as a plain command, as in "FOO=1 time ls"; the shell keyword form
// is unwrapped by the parser. -o is excluded because it writes a file.
var timeWrapper = CommandNormalizer{
	Command:    "time",
	FlagsNoArg: []string{"-p", "-l", "-h", "-v", "-q"},
}

// wrappers run the command in their trailing arguments, so they are
// dropped entirely: "timeout 5 ls" normalizes to "ls".
var wrappers = map[string]*CommandNormalizer{
	"time":    &timeWrapper,
	"timeout": &timeoutWrapper,
}

// Command normalizes a command given its pre-parsed arguments from the
// shell AST. args[0] is the command name, args[1:] are the arguments.
// Leading wrappers are dropped, global flags are stripped and the
// normalized command is returned as a joined string. Returns the input
// unchanged if no normalizer matches.
func Command(args []string) string {
	args = unwrap(args)
	if len(args) == 0 {
		return ""
	}
	n, ok := normalizers[args[0]]
	if !ok {
		return strings.Join(args, " ")
	}
	return n.normalize(args[1:])
}

// unwrap drops leading wrappers with their flags and operands. A wrapper
// with an unrecognized flag or no command to run is kept as written.
func unwrap(args []string) []string {
	for len(args) > 0 {
		w, ok := wrappers[args[0]]
		if !ok {
			return args
		}
		rest := args[1:]
		i := w.skipFlags(rest)
		if i < len(rest) && strings.HasPrefix(rest[i], "-") {
			return args // unrecognized flag
		}
		i += w.Operands
		if i >= len(rest) {
			return args // nothing to run
		}
		args = rest[i:]
	}
	return args
}

func (n *CommandNormalizer) normalize(args []string) string {
	rest := args[n.skipFlags(args):]
	if len(rest) == 0 {
		return n.Command
	}
	return n.Command + " " + strings.Join(rest, " ")
}

// skipFlags returns the index of the first token in args that is neither
// one of n's flags nor a flag's argument.
func (n *CommandNormalizer) skipFlags(args []string) int {
	i := 0
	for i < len(args) {
		tok := args[i]
		switch {
		case n.isPrefixFlag(tok), n.isFlagNoArg(tok):
			i++
		case n.isFlagWithArg(tok):
			i += 2
		default:
			return i
		}
	}
	return len(args)
}

func (n *CommandNormalizer) isPrefixFlag(tok string) bool {
	for _, p := range n.FlagPrefixes {
		if strings.HasPrefix(tok, p) && len(tok) > len(p) {
			return true
		}
	}
	return false
}

func (n *CommandNormalizer) isFlagWithArg(tok string) bool {
	for _, f := range n.FlagsWithArg {
		if tok == f {
			return true
		}
	}
	return false
}

func (n *CommandNormalizer) isFlagNoArg(tok string) bool {
	for _, f := range n.FlagsNoArg {
		if tok == f {
			return true
		}
	}
	return false
}
