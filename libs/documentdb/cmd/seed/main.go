package main

import (
	"context"
	"errors"
	"log"
	"os"

	"libs/documentdb"
	"libs/documentdb/seed"

	"github.com/spf13/cobra"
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
		Long: `On an empty database (no seed data):

  up       validate → migrate up → insert catalog + provider fixtures
  down     Remove all seeded documents
  validate Check fixtures against catalog JSON (no database)`,
	}

	var dryRun bool
	up := &cobra.Command{
		Use:   "up",
		Short: "Migrate up and seed catalog + providers",
		RunE: withClient(func(ctx context.Context, client *documentdb.Client, _ []string) error {
			return seed.Up(ctx, client, seed.Options{DryRun: dryRun})
		}),
	}
	up.Flags().BoolVar(&dryRun, "dry-run", false, "Validate fixtures without migrating or writing")
	root.AddCommand(up)

	root.AddCommand(&cobra.Command{
		Use:   "down",
		Short: "Delete all catalog and provider seed data",
		RunE: withClient(func(ctx context.Context, client *documentdb.Client, _ []string) error {
			database := client.DB()
			if database == nil {
				return errors.New("documentdb: database not configured")
			}
			return seed.Down(ctx, database)
		}),
	})

	root.AddCommand(&cobra.Command{
		Use:   "validate",
		Short: "Validate provider fixtures against embedded catalog slugs",
		RunE: func(_ *cobra.Command, _ []string) error {
			return seed.Validate()
		},
	})

	return root
}

func withClient(
	run func(context.Context, *documentdb.Client, []string) error,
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

		return run(ctx, client, args)
	}
}