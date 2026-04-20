package main

import (
	"github.com/urfave/cli/v2"

	"github.com/miqdadyyy/gorago/cmd/cli/commands"
)

func InitializeCommands() []*cli.Command {
	h := InitHandler()

	cmd := make([]*cli.Command, 0)
	cmd = append(cmd, commands.InitMigrationCommands(h)...)

	return cmd
}
