package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"x-ui/config"
	"x-ui/internal/database"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var (
	showVersionFlag bool
	nodeEnvFile     string
)

var legacyBoolFlags = map[string]struct{}{
	"reset":         {},
	"factory-reset": {},
	"show":          {},
	"remove_secret": {},
	"getListen":     {},
	"getCert":       {},
	"enabletgbot":   {},
	"v":             {},
	"version":       {},
}

// NormalizeCLIArgs converts legacy single-dash long flags (e.g. -webCert, -show true)
// into POSIX/Cobra double-dash form while leaving short single-letter flags untouched.
func NormalizeCLIArgs(args []string) []string {
	out := make([]string, 0, len(args))
	stopParsing := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if stopParsing {
			out = append(out, arg)
			continue
		}
		if arg == "--" {
			stopParsing = true
			out = append(out, arg)
			continue
		}
		if arg == "-v" {
			arg = "--version"
		} else if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && len(arg) > 2 {
			arg = "-" + arg
		}

		if strings.HasPrefix(arg, "--") && !strings.Contains(arg, "=") {
			name := strings.TrimPrefix(arg, "--")
			if _, isBool := legacyBoolFlags[name]; isBool && i+1 < len(args) {
				next := strings.ToLower(args[i+1])
				if next == "true" || next == "false" {
					out = append(out, fmt.Sprintf("--%s=%s", name, next))
					i++
					continue
				}
			}
		}
		out = append(out, arg)
	}
	return out
}

func loadPanelEnv() {
	if envFile := strings.TrimSpace(os.Getenv("XUI_ENV_FILE")); envFile != "" {
		_ = godotenv.Load(envFile)
	}
	_ = godotenv.Load("/etc/x-ui/x-ui.env", "/usr/local/x-ui/.env", ".env")
}

func loadNodeEnv(args []string) {
	envFile := strings.TrimSpace(os.Getenv("XUI_ENV_FILE"))
	portVal := strings.TrimSpace(os.Getenv("XUI_NODE_PORT"))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--env" && i+1 < len(args):
			envFile = strings.TrimSpace(args[i+1])
		case strings.HasPrefix(arg, "--env="):
			envFile = strings.TrimSpace(strings.TrimPrefix(arg, "--env="))
		case arg == "--port" && i+1 < len(args):
			portVal = strings.TrimSpace(args[i+1])
		case strings.HasPrefix(arg, "--port="):
			portVal = strings.TrimSpace(strings.TrimPrefix(arg, "--port="))
		}
	}

	if envFile != "" {
		_ = godotenv.Load(envFile)
		return
	}
	if portVal != "" {
		portEnv := filepath.Join("/etc/x-ui", fmt.Sprintf("x-ui-node-%s.env", portVal))
		if _, err := os.Stat(portEnv); err == nil {
			_ = godotenv.Load(portEnv)
			return
		}
	}
	_ = godotenv.Load("/etc/x-ui/x-ui-node.env")
}

func ensureDBInitialized() error {
	if database.GetDB() != nil {
		return nil
	}
	return database.InitDB(config.GetDBPath())
}

var rootCmd = &cobra.Command{
	Use:   "x-ui",
	Short: "TX-UI Xray web panel & remote node agent",
	Long:  `TX-UI is a web panel and remote node agent for Xray-core.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		switch cmd.Name() {
		case "node":
			loadNodeEnv(os.Args[1:])
		case "version", "help":
			// No env needed
		default:
			if !showVersionFlag {
				loadPanelEnv()
			}
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		if showVersionFlag {
			fmt.Println(config.GetVersion())
			return
		}
		if len(args) > 0 {
			_ = cmd.Help()
			os.Exit(1)
		}
		RunWebServer()
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print TX-UI version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(config.GetVersion())
	},
}

func init() {
	rootCmd.Flags().BoolVarP(&showVersionFlag, "version", "v", false, "Show TX-UI version")
	rootCmd.AddCommand(versionCmd)
}

func Execute() {
	if len(os.Args) > 1 {
		os.Args = append([]string{os.Args[0]}, NormalizeCLIArgs(os.Args[1:])...)
	}
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
