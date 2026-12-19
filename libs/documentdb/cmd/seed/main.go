package main

import (
	"context"
	"errors"
	"log"
	"os"

	"libs/documentdb"
	"libs/documentdb/seed"

	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	os.Exit(run())
}

func run() int {
	if err := newCLIRoot().Execute(); err != nil {
		log.Printf("seed: %v", err)
		return 1
	}
	return 0
}

func newCLIRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "seed",
		Short: "Greenfield seed: billing catalog + sandbox provider fixtures",
		Long: `Run after migrate-up on an empty database.

  up       Insert full catalog and 10 sandbox provider fixtures
  down     Remove all seeded documents
  validate Check fixtures against catalog JSON (no database)`,
	}

	var dryRun bool
	up := &cobra.Command{
		Use:   "up",
		Short: "Insert catalog and provider fixtures (empty seeded collections only)",
		RunE: withDB(func(ctx context.Context, database *mongo.Database, _ []string) error {
			return seed.Up(ctx, database, seed.Options{DryRun: dryRun})
		}),
	}
	up.Flags().BoolVar(&dryRun, "dry-run", false, "Validate fixtures without writing to the database")
	root.AddCommand(up)

	root.AddCommand(&cobra.Command{
		Use:   "down",
		Short: "Delete all catalog and provider seed data",
		RunE: withDB(func(ctx context.Context, database *mongo.Database, _ []string) error {
			return seed.Down(ctx, database)
		}),
	})

	root.AddCommand(&cobra.Command{
		Use:   "validate",
		Short: "Validate the 10 provider fixtures against embedded catalog slugs",
		RunE: func(_ *cobra.Command, _ []string) error {
			return seed.Validate()
		},
	})

	return root
}

func withDB(
	run func(context.Context, *mongo.Database, []string) error,
) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		client, err := documentdb.NewClient(ctx)
		if err != nil {
			return err
		}
		defer client.Disconnect(ctx)

		database := client.DB()
		if database == nil {
			return errors.New("documentdb: database not configured")
		}
		return run(ctx, database, args)
	}
}