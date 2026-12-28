package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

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
		Use:   "up [N]",
		Short: "Apply all pending migrations, or only the next N",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return withDocumentDB(migrator.ApplyPending)(cmd, args)
			}
			n, err := strconv.Atoi(args[0])
			if err != nil || n < 1 {
				return fmt.Errorf("N must be a whole number of at least 1, got %q", args[0])
			}
			return withDocumentDB(func(ctx context.Context, db *documentdb.Client) error {
				return migrator.ApplyNext(ctx, db, n)
			})(cmd, args)
		},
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
