package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"

	"x-ui/config"
	"x-ui/internal/database"
	"x-ui/internal/web/service"

	"github.com/spf13/cobra"
)

var migrateSQLitePath string

var migrateCmd = &cobra.Command{
	Use:   "migrate [schema | sqlite-to-pg | pg-to-sqlite | test-pg]",
	Short: "Migrate database schema, test PostgreSQL, or transfer data between SQLite and PostgreSQL",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		loadPanelEnv()
		if len(args) == 0 {
			MigrateDb()
			return
		}
		switch strings.ToLower(strings.TrimSpace(args[0])) {
		case "schema", "init":
			MigrateDb()
		case "sqlite-to-pg", "to-pg", "to-postgres":
			MigrateSQLiteToPostgres()
		case "pg-to-sqlite", "to-sqlite":
			MigratePostgresToSQLite()
		case "test-pg", "check-pg", "ping-pg":
			TestPostgres()
		default:
			fmt.Fprintf(os.Stderr, "Unknown migrate target %q\n\n", args[0])
			_ = cmd.Usage()
			os.Exit(1)
		}
	},
}

func init() {
	migrateCmd.Flags().StringVar(&migrateSQLitePath, "sqlite", "", "Optional path to source/destination SQLite DB file")
	rootCmd.AddCommand(migrateCmd)
}

func resolveSQLitePath() string {
	if strings.TrimSpace(migrateSQLitePath) != "" {
		return strings.TrimSpace(migrateSQLitePath)
	}
	return config.GetDBPath()
}

func TestPostgres() {
	loadPanelEnv()
	if err := database.TestPostgresConnection(); err != nil {
		log.Fatalf("PostgreSQL connection test failed: %v", err)
	}
	fmt.Println("PostgreSQL connection test succeeded!")
}

func MigrateDb() {
	loadPanelEnv()
	if err := database.InitDB(config.GetDBPath()); err != nil {
		log.Fatal(err)
	}
	defer func() { _ = database.CloseDB() }()

	fmt.Println("Start migrating database...")
	inboundService := service.InboundService{}
	inboundService.MigrateDB()
	fmt.Println("Migration done!")
}

func MigrateSQLiteToPostgres() {
	loadPanelEnv()
	if config.GetDBType() != config.DBTypePostgres {
		log.Fatal("Current database configuration is not PostgreSQL (set XUI_DB_TYPE=postgres in /etc/x-ui/x-ui.env or environment).")
	}

	sqlitePath := resolveSQLitePath()
	if _, err := os.Stat(sqlitePath); err != nil {
		log.Fatalf("SQLite database file not found at %s: %v", sqlitePath, err)
	}

	fmt.Println("Connecting to PostgreSQL...")
	if err := database.InitDB(""); err != nil {
		log.Fatalf("Failed to initialize PostgreSQL connection: %v", err)
	}
	defer func() { _ = database.CloseDB() }()

	fmt.Printf("Migrating all data from SQLite (%s) to PostgreSQL...\n", sqlitePath)
	if err := database.ImportSQLiteToPostgres(sqlitePath); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	inboundService := service.InboundService{}
	inboundService.MigrateDB()
	fmt.Println("Data migration from SQLite to PostgreSQL completed successfully!")
}

func MigratePostgresToSQLite() {
	loadPanelEnv()
	if config.GetDBType() != config.DBTypePostgres {
		log.Fatal("PostgreSQL is not configured in /etc/x-ui/x-ui.env or environment. Cannot export from PostgreSQL.")
	}

	fmt.Println("Connecting to PostgreSQL...")
	if err := database.InitDB(""); err != nil {
		log.Fatalf("Failed to initialize PostgreSQL connection: %v", err)
	}
	defer func() { _ = database.CloseDB() }()

	sqlitePath := resolveSQLitePath()
	fmt.Printf("Exporting all data from PostgreSQL to SQLite (%s)...\n", sqlitePath)
	if err := database.ExportPostgresToSQLite(sqlitePath); err != nil {
		log.Fatalf("Export to SQLite failed: %v", err)
	}

	fmt.Println("Data export from PostgreSQL to SQLite completed successfully!")
}
