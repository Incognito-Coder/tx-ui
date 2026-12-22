package cmd

import (
	"x-ui/internal/database"

	"github.com/spf13/cobra"
)

var resetCmd = &cobra.Command{
	Use:           "reset",
	Aliases:       []string{"factory-reset"},
	Short:         "Factory reset: clear inbounds, clients, staff, and restore default settings & admin user",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		defer func() { _ = database.CloseDB() }()
		return FactoryReset()
	},
}

func init() {
	rootCmd.AddCommand(resetCmd)
}
