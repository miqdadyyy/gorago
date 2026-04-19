package commands

import (
	"github.com/urfave/cli/v2"

	clihandler "github.com/Aincrads/go-project-template/internal/handler/cli"
)

func InitMigrationCommands(h *clihandler.Handler) []*cli.Command {
	return []*cli.Command{
		{
			Name:   "migrate:up",
			Usage:  "Command to up all migrations",
			Action: h.HandleUpMigration,
		},
		{
			Name:   "migrate:down",
			Usage:  "Command to down all migrations",
			Action: h.HandleDownMigration,
		},
		{
			Name:   "migrate:fix-dirty",
			Usage:  "Fix failed migration version",
			Action: h.HandleFixDirtyMigration,
		},
		{
			Name:   "migrate:refresh",
			Usage:  "Refresh All Migration",
			Action: h.HandleRefreshMigration,
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "seed",
					Usage: "With seed all data",
				},
			},
		},
	}
}
