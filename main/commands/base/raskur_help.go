//go:build raskur

package base

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func Help(w io.Writer, args []string) {
	if len(args) == 0 {
		PrintUsage(w, RootCommand)
		return
	}
	for _, cmd := range RootCommand.Commands {
		if cmd.Name() == args[0] {
			buildCommandText(cmd)
			fmt.Fprintf(w, "usage: %s\n\n%s\n", cmd.UsageLine, strings.TrimSpace(cmd.Long))
			return
		}
	}
	fmt.Fprintf(os.Stderr, "%s help %s: unknown help topic. Run '%s help'.\n", CommandEnv.Exec, args[0], CommandEnv.Exec)
	SetExitStatus(2)
	Exit()
}

func PrintUsage(w io.Writer, cmd *Command) {
	buildCommandText(cmd)
	fmt.Fprintf(w, "%s\n\nUsage:\n\n\t%s <command> [arguments]\n\nThe commands are:\n\n", strings.TrimSpace(cmd.Long), cmd.UsageLine)
	for _, c := range cmd.Commands {
		fmt.Fprintf(w, "\t%-12s %s\n", c.Name(), c.Short)
	}
	fmt.Fprintf(w, "\nUse \"%s help <command>\" for more information about a command.\n", CommandEnv.Exec)
}

func buildCommandText(cmd *Command) {
	cmd.UsageLine = strings.ReplaceAll(cmd.UsageLine, "{{.Exec}}", CommandEnv.Exec)
	cmd.Long = strings.ReplaceAll(cmd.Long, "{{.Exec}}", CommandEnv.Exec)
}
