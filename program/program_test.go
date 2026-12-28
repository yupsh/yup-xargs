package program_test

import (
	"context"
	"slices"
	"testing"

	"github.com/gloo-foo/cli"
	"github.com/gloo-foo/cli/clitest"
	gloo "github.com/gloo-foo/framework"

	"github.com/yupsh/yup-xargs/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), nil, []clitest.Case{
		{Stdin: stdin, Stdout: "b a\n"},
		{Args: []string{"-n1"}, Stdin: stdin, Stdout: "b\na\n"},
		{Args: []string{"-n1", "echo", "-n", "x"}, Stdin: stdin, Stdout: "x b\nx a\n"},
		{Args: []string{"-0", "echo"}, Stdin: "a b\x00c\x00", Stdout: "a b c\n"},
		{Args: []string{"-I{}", "echo", "{}-{}"}, Stdin: stdin, Stdout: "b-b\na-a\n"},
		{Args: []string{"-P2", "-n1", "echo"}, Stdin: stdin, Stdout: "b\na\n"},
		{Args: []string{"-n1", "false"}, Stdin: stdin, Stderr: "exit status 1", Status: 1},
	})
}

// TestProgram_Exec checks that xargs runs the programs of a shell, if there is one.
func TestProgram_Exec(t *testing.T) {
	for _, tt := range []struct {
		name  string
		args  []string
		want  []string
		calls [][]string
	}{
		{
			name: "a command", args: []string{"-n1", "say", "x"},
			want: []string{"!", "!"}, calls: [][]string{{"say", "x", "a"}, {"say", "x", "b"}},
		},
		{
			name: "one word", args: []string{"-n1", "say"},
			want: []string{"!", "!"}, calls: [][]string{{"say", "a"}, {"say", "b"}},
		},
		{name: "no command", args: []string{"-n1"}, want: []string{"a", "b"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls [][]string
			source, err := program.New().Stage(cli.Call{
				Stdin: cli.Words([]string{"a", "b"}), Args: tt.args,
				Exec: func(argv []string) cli.Command {
					calls = append(calls, argv)
					return shout{}
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for item := range source.Stream(t.Context()).Chan() {
				got = append(got, string(item.Value))
			}
			if !slices.Equal(got, tt.want) || !slices.EqualFunc(calls, tt.calls, slices.Equal) {
				t.Errorf("got %q after the calls %q", got, calls)
			}
		})
	}
}

// shout is a command that writes one line.
type shout struct{}

func (shout) Execute(ctx context.Context, _ gloo.Stream[[]byte]) gloo.Stream[[]byte] {
	return cli.Words([]string{"!"}).Stream(ctx)
}
