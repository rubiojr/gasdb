package main

import (
	"context"
	"log/slog"

	"github.com/rubiojr/gasdb/internal/gasdb"
	"github.com/urfave/cli/v2"
)

func updateCommand() *cli.Command {
	return &cli.Command{
		Name:  "update",
		Usage: "Update the fuel price database",
		Flags: []cli.Flag{
			databaseFlag(),
		},
		Action: updateAction,
	}
}

func updateAction(c *cli.Context) error {
	ctx := context.Background()
	storage, err := gasdb.NewStorage(ctx, c.String(databaseFlagName), slog.New(slog.DiscardHandler))
	if err != nil {
		return err
	}
	return storage.UpdateDBAll(ctx)
}
