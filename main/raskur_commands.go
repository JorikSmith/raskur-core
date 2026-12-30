//go:build raskur

package main

import "github.com/xtls/xray-core/main/commands/base"

var extraCommands []*base.Command

func init() {
	base.CommandEnv.Exec = "raskur-core"
	base.RootCommand.UsageLine = base.CommandEnv.Exec
}
