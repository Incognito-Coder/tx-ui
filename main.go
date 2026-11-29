package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	_ "time/tzdata"
	_ "unsafe"
	"x-ui/cmd"
	"x-ui/config"

	"github.com/joho/godotenv"
)

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envIntOrDefault(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return def
}

func main() {
	_ = godotenv.Load("/etc/x-ui/x-ui-node.env", "/etc/x-ui/x-ui.env", "/usr/local/x-ui/.env", ".env")

	if len(os.Args) < 2 {
		cmd.RunWebServer()
		return
	}

	var showVersion bool
	flag.BoolVar(&showVersion, "v", false, "show version")

	runCmd := flag.NewFlagSet("run", flag.ExitOnError)

	nodeCmd := flag.NewFlagSet("node", flag.ExitOnError)
	var nodeListen string
	var nodePort int
	var nodeToken string
	var nodeCert string
	var nodeKey string
	var nodeDataDir string
	nodeCmd.StringVar(&nodeListen, "listen", envOrDefault("XUI_NODE_LISTEN", "0.0.0.0"), "Node listen IP (XUI_NODE_LISTEN)")
	nodeCmd.IntVar(&nodePort, "port", envIntOrDefault("XUI_NODE_PORT", 62050), "Node TLS control port (XUI_NODE_PORT)")
	nodeCmd.StringVar(&nodeToken, "token", os.Getenv("XUI_NODE_TOKEN"), "Node authentication token (XUI_NODE_TOKEN)")
	nodeCmd.StringVar(&nodeCert, "cert", os.Getenv("XUI_NODE_CERT"), "Path to node TLS certificate PEM (XUI_NODE_CERT)")
	nodeCmd.StringVar(&nodeKey, "key", os.Getenv("XUI_NODE_KEY"), "Path to node TLS private key PEM (XUI_NODE_KEY)")
	nodeCmd.StringVar(&nodeDataDir, "data-dir", os.Getenv("XUI_NODE_DATA_DIR"), "Node agent state & cert directory (XUI_NODE_DATA_DIR)")

	settingCmd := flag.NewFlagSet("setting", flag.ExitOnError)
	var port int
	var username string
	var password string
	var webBasePath string
	var listenIP string
	var getListen bool
	var webCertFile string
	var webKeyFile string
	var tgbottoken string
	var tgbotchatid string
	var enabletgbot bool
	var tgbotRuntime string
	var reset bool
	var factoryReset bool
	var show bool
	var getCert bool
	var remove_secret bool
	settingCmd.BoolVar(&reset, "reset", false, "Reset all settings")
	settingCmd.BoolVar(&factoryReset, "factory-reset", false, "Factory reset all data, settings, inbounds, clients, and staff")
	settingCmd.BoolVar(&show, "show", false, "Display current settings")
	settingCmd.BoolVar(&remove_secret, "remove_secret", false, "Remove secret key")
	settingCmd.IntVar(&port, "port", 0, "Set panel port number")
	settingCmd.StringVar(&username, "username", "", "Set login username")
	settingCmd.StringVar(&password, "password", "", "Set login password")
	settingCmd.StringVar(&webBasePath, "webBasePath", "", "Set base path for Panel")
	settingCmd.StringVar(&listenIP, "listenIP", "", "set panel listenIP IP")
	settingCmd.BoolVar(&getListen, "getListen", false, "Display current panel listenIP IP")
	settingCmd.BoolVar(&getCert, "getCert", false, "Display current certificate settings")
	settingCmd.StringVar(&webCertFile, "webCert", "", "Set path to public key file for panel")
	settingCmd.StringVar(&webKeyFile, "webCertKey", "", "Set path to private key file for panel")
	settingCmd.StringVar(&tgbottoken, "tgbottoken", "", "Set token for Telegram bot")
	settingCmd.StringVar(&tgbotRuntime, "tgbotRuntime", "", "Set cron time for Telegram bot notifications")
	settingCmd.StringVar(&tgbotchatid, "tgbotchatid", "", "Set chat ID for Telegram bot notifications")
	settingCmd.BoolVar(&enabletgbot, "enabletgbot", false, "Enable notifications via Telegram bot")

	oldUsage := flag.Usage
	flag.Usage = func() {
		oldUsage()
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("    run            run web panel")
		fmt.Println("    node           run remote Xray node agent")
		fmt.Println("    migrate        migrate form other/old x-ui")
		fmt.Println("    setting        set settings")
		fmt.Println("    reset          factory reset all panel data and restore defaults")
	}

	flag.Parse()
	if showVersion {
		fmt.Println(config.GetVersion())
		return
	}

	switch os.Args[1] {
	case "run":
		err := runCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		cmd.RunWebServer()
	case "node":
		err := nodeCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		cmd.RunNodeAgent(nodeListen, nodePort, nodeToken, nodeCert, nodeKey, nodeDataDir)
	case "migrate":
		cmd.MigrateDb()
	case "reset", "factory-reset":
		cmd.FactoryReset()
	case "setting":
		err := settingCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		if factoryReset {
			cmd.FactoryReset()
		} else if reset {
			cmd.ResetSetting()
		} else {
			cmd.UpdateSetting(port, username, password, webBasePath, listenIP)
		}
		if show {
			cmd.ShowSetting(show)
		}
		if getListen {
			cmd.GetListenIP(getListen)
		}
		if getCert {
			cmd.GetCertificate(getCert)
		}
		if (tgbottoken != "") || (tgbotchatid != "") || (tgbotRuntime != "") {
			cmd.UpdateTgbotSetting(tgbottoken, tgbotchatid, tgbotRuntime)
		}
		if remove_secret {
			cmd.RemoveSecret()
		}
		if enabletgbot {
			cmd.UpdateTgbotEnableSts(enabletgbot)
		}
	case "cert":
		err := settingCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		if reset {
			cmd.UpdateCert("", "")
		} else {
			cmd.UpdateCert(webCertFile, webKeyFile)
		}
	default:
		fmt.Println("Invalid subcommands")
		fmt.Println()
		runCmd.Usage()
		fmt.Println()
		nodeCmd.Usage()
		fmt.Println()
		settingCmd.Usage()
	}
}
