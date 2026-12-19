package main

import (
	"context"
	"log"
	"os"

	"libs/documentdb"
	"libs/documentdb/migrator"

	"github.com/spf13/cobra"
)

func main() {
	os.Exit(run())
}

func run() int {
	if err := newCLIRoot().Execute(); err != nil {
		return 1
	}
	return 0
}

func newCLIRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "migrate",
		Short: "MongoDB schema migrations (golang-migrate)",
	}

	root.AddCommand(
		newApplyPendingCommand(),
		newRollbackLastCommand(),
		newInspectStateCommand(),
	)

	return root
}

func newApplyPendingCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Apply pending migrations",
		RunE: withDocumentDB(func(ctx context.Context, db *documentdb.Client) error {
			return migrator.ApplyPending(ctx, db)
		}),
	}
}

func newRollbackLastCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Roll back the last migration",
		RunE: withDocumentDB(func(ctx context.Context, db *documentdb.Client) error {
			return migrator.RollbackLast(ctx, db)
		}),
	}
}

func newInspectStateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the applied migration revision",
		RunE: withDocumentDB(func(ctx context.Context, db *documentdb.Client) error {
			state, err := migrator.InspectState(ctx, db)
			if err != nil {
				return err
			}
			log.Printf("%s", state)
			return nil
		}),
	}
}

func withDocumentDB(
	run func(context.Context, *documentdb.Client) error,
) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		db, err := documentdb.NewClient(ctx)
		if err != nil {
			return err
		}
		defer db.Disconnect(ctx)

		return run(ctx, db)
	}
}
