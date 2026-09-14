package dbs

import (
	"log"

	"qvault/dbs"

	"github.com/spf13/cobra"
)

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dbs",
		Short: "database manager",
	}

	cmd.AddCommand(
		createDB(),
		enableWALDB(),
		vacuumDB(),
	)

	return cmd
}

func createDB() *cobra.Command {
	var enableWAL bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "create a database",
		Run: func(cmd *cobra.Command, args []string) {
			if enableWAL {
				if err := dbs.EnableWAL(); err != nil {
					log.Fatal(err)
				}
			}

			err := dbs.CreateDB()
			if err != nil {
				log.Fatal(err)
			}

			err = dbs.CreateIndexes()
			if err != nil {
				log.Fatal(err)
			}
		},
	}

	cmd.Flags().BoolVar(&enableWAL, "wal", false, "enable SQLite WAL mode")

	return cmd
}

func enableWALDB() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "enable-wal",
		Short: "enable SQLite WAL mode",
		Run: func(cmd *cobra.Command, args []string) {
			if err := dbs.EnableWAL(); err != nil {
				log.Fatal(err)
			}
		},
	}

	return cmd
}

func vacuumDB() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vacuum",
		Short: "vacuum the database",
		Run: func(cmd *cobra.Command, args []string) {
			if err := dbs.Vacuum(); err != nil {
				log.Fatal(err)
			}
		},
	}

	return cmd
}
