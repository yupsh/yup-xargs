// Command yup-xargs runs a command with arguments from the standard input.
package main

import (
	"slices"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-xargs"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `xargs [OPTION]... [COMMAND [INITIAL-ARG...]]

Run COMMAND with arguments read from standard input.
With no COMMAND, write the arguments, as echo does.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "xargs",
		Summary:  "build and execute command lines from standard input",
		Synopsis: synopsis,
		Build:    build,
		Operands: cli.OperandsLast,
		Flags: []cli.Flag[command.Settings]{
			cli.Int[command.XargsMaxArgs]("max-args", "n", "use at most MAX-ARGS arguments per command line"),
			cli.Text[command.XargsReplace]("replace", "I", "replace REPLACE-STR in INITIAL-ARGS with each input line"),
			cli.Bool("null", "0", "arguments end with NUL, not with a blank", command.XargsNull),
			cli.Int[command.XargsMaxProcs]("max-procs", "P", "run up to MAX-PROCS commands at the same time"),
		},
	}
}

// build reads the arguments from the standard input. The operands are the command.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	options := slices.Concat(inv.Options, []command.Option{command.XargsCommand(inv.Operands)})
	return cli.Lines(inv.Stdin), command.Xargs(options...), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
