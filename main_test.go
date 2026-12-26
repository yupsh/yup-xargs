package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), nil, []clitest.Case{
		{Stdin: stdin, Stdout: "b a\n"},
		{Args: []string{"-n1"}, Stdin: stdin, Stdout: "b\na\n"},
		{Args: []string{"-n1", "echo", "-n", "x"}, Stdin: stdin, Stdout: "x b\nx a\n"},
		{Args: []string{"-0", "echo"}, Stdin: "a b\x00c\x00", Stdout: "a b c\n"},
		{Args: []string{"-I{}", "echo", "{}-{}"}, Stdin: stdin, Stdout: "b-b\na-a\n"},
		{Args: []string{"-P2", "-n1", "echo"}, Stdin: stdin, Stdout: "b\na\n"},
		{Args: []string{"-n1", "false"}, Stdin: stdin, Stderr: "exit status 1", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
