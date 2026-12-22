package cmd

import (
	"fmt"
	"log"

	"x-ui/internal/database"
	"x-ui/internal/logger"
	"x-ui/internal/util/crypto"
	"x-ui/internal/web/service"

	"github.com/spf13/cobra"
)

var settingCmd = &cobra.Command{
	Use:          "setting",
	Short:        "Manage panel settings",
	SilenceUsage: true,
	SilenceErrors: true,
}

var (
	port          int
	username      string
	password      string
	webBasePath   string
	listenIP      string
	getListen     bool
	webCertFile   string
	webKeyFile    string
	tgbottoken    string
	tgbotchatid   string
	enabletgbot   bool
	tgbotRuntime  string
	reset         bool
	show          bool
	getCert       bool
	remove_secret bool
	factoryReset  bool
)

func init() {
	rootCmd.AddCommand(settingCmd)

	settingCmd.Flags().BoolVar(&reset, "reset", false, "Reset all settings")
	settingCmd.Flags().BoolVar(&factoryReset, "factory-reset", false, "Factory reset: clear inbounds, clients, staff, and restore default settings & admin user")
	settingCmd.Flags().BoolVar(&show, "show", false, "Display current settings")
	settingCmd.Flags().BoolVar(&remove_secret, "remove_secret", false, "Remove secret key")
	settingCmd.Flags().IntVar(&port, "port", 0, "Set panel port number")
	settingCmd.Flags().StringVar(&username, "username", "", "Set login username")
	settingCmd.Flags().StringVar(&password, "password", "", "Set login password")
	settingCmd.Flags().StringVar(&webBasePath, "webBasePath", "", "Set base path for Panel")
	settingCmd.Flags().StringVar(&listenIP, "listenIP", "", "set panel listenIP IP")
	settingCmd.Flags().BoolVar(&getListen, "getListen", false, "Display current panel listenIP IP")
	settingCmd.Flags().BoolVar(&getCert, "getCert", false, "Display current certificate settings")
	settingCmd.Flags().StringVar(&webCertFile, "webCert", "", "Set path to public key file for panel")
	settingCmd.Flags().StringVar(&webKeyFile, "webCertKey", "", "Set path to private key file for panel")
	settingCmd.Flags().StringVar(&tgbottoken, "tgbottoken", "", "Set token for Telegram bot")
	settingCmd.Flags().StringVar(&tgbotRuntime, "tgbotRuntime", "", "Set cron time for Telegram bot notifications")
	settingCmd.Flags().StringVar(&tgbotchatid, "tgbotchatid", "", "Set chat ID for Telegram bot notifications")
	settingCmd.Flags().BoolVar(&enabletgbot, "enabletgbot", false, "Enable notifications via Telegram bot")

	settingCmd.RunE = func(cmd *cobra.Command, args []string) error {
		defer func() { _ = database.CloseDB() }()
		hadAction := false
		if factoryReset {
			hadAction = true
			if err := FactoryReset(); err != nil {
				return err
			}
		} else if reset {
			hadAction = true
			if err := ResetSetting(); err != nil {
				return err
			}
		} else if cmd.Flags().Changed("port") ||
			cmd.Flags().Changed("username") ||
			cmd.Flags().Changed("password") ||
			cmd.Flags().Changed("webBasePath") ||
			cmd.Flags().Changed("listenIP") {
			hadAction = true
			if err := UpdateSetting(port, username, password, webBasePath, listenIP); err != nil {
				return err
			}
		}
		if cmd.Flags().Changed("webCert") || cmd.Flags().Changed("webCertKey") {
			hadAction = true
			if err := UpdateCert(webCertFile, webKeyFile); err != nil {
				return err
			}
		}
		if show {
			hadAction = true
			if err := ShowSetting(show); err != nil {
				return err
			}
		}
		if getListen {
			hadAction = true
			if err := GetListenIP(getListen); err != nil {
				return err
			}
		}
		if getCert {
			hadAction = true
			if err := GetCertificate(getCert); err != nil {
				return err
			}
		}
		if (tgbottoken != "") || (tgbotchatid != "") || (tgbotRuntime != "") {
			hadAction = true
			if err := UpdateTgbotSetting(tgbottoken, tgbotchatid, tgbotRuntime); err != nil {
				return err
			}
		}
		if remove_secret {
			hadAction = true
			if err := RemoveSecret(); err != nil {
				return err
			}
		}
		if cmd.Flags().Changed("enabletgbot") {
			hadAction = true
			if err := UpdateTgbotEnableSts(enabletgbot); err != nil {
				return err
			}
		}
		if !hadAction {
			return cmd.Help()
		}
		return nil
	}
}

func FactoryReset() error {
	if err := ensureDBInitialized(); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	settingService := service.SettingService{}
	if err := settingService.FactoryReset(); err != nil {
		return fmt.Errorf("failed to perform factory reset: %w", err)
	}

	fmt.Println("Panel has been successfully reset to factory settings.")
	fmt.Println("Default login credentials:")
	fmt.Println("  Username: admin")
	fmt.Println("  Password: admin")
	fmt.Println("  Port: 2053")
	fmt.Println("  WebBasePath: /")
	return nil
}

func ResetSetting() error {
	if err := ensureDBInitialized(); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	settingService := service.SettingService{}
	if err := settingService.ResetSettings(); err != nil {
		return fmt.Errorf("failed to reset settings: %w", err)
	}
	fmt.Println("Settings successfully reset.")
	return nil
}

func ShowSetting(show bool) error {
	if show {
		if err := ensureDBInitialized(); err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		settingService := service.SettingService{}
		port, err := settingService.GetPort()
		if err != nil {
			fmt.Println("get current port failed, error info:", err)
		}

		webBasePath, err := settingService.GetBasePath()
		if err != nil {
			fmt.Println("get webBasePath failed, error info:", err)
		}

		certFile, err := settingService.GetCertFile()
		if err != nil {
			fmt.Println("get cert file failed, error info:", err)
		}
		keyFile, err := settingService.GetKeyFile()
		if err != nil {
			fmt.Println("get key file failed, error info:", err)
		}

		userService := service.UserService{}
		userModel, err := userService.GetFirstUser()
		if err != nil {
			fmt.Println("get current user info failed, error info:", err)
		}

		if userModel == nil || userModel.Username == "" || userModel.Password == "" {
			fmt.Println("current username or password is empty")
		}

		fmt.Println("current panel settings as follows:")
		if certFile == "" || keyFile == "" {
			fmt.Println("Warning: Panel is not secure with SSL")
		} else {
			fmt.Println("Panel is secure with SSL")
		}

		hasDefaultCredential := userModel != nil && userModel.Username == "admin" && crypto.CheckPasswordHash(userModel.Password, "admin")

		fmt.Println("hasDefaultCredential:", hasDefaultCredential)
		fmt.Println("port:", port)
		fmt.Println("webBasePath:", webBasePath)
	}
	return nil
}

func UpdateTgbotEnableSts(status bool) error {
	if err := ensureDBInitialized(); err != nil {
		return err
	}
	settingService := service.SettingService{}
	currentTgSts, err := settingService.GetTgbotEnabled()
	if err != nil {
		return err
	}
	logger.Infof("current enabletgbot status[%v],need update to status[%v]", currentTgSts, status)
	if currentTgSts != status {
		if err := settingService.SetTgbotEnabled(status); err != nil {
			return err
		}
		logger.Infof("SetTgbotEnabled[%v] success", status)
	}
	return nil
}

func UpdateTgbotSetting(tgBotToken string, tgBotChatid string, tgBotRuntime string) error {
	if err := ensureDBInitialized(); err != nil {
		return fmt.Errorf("error initializing database: %w", err)
	}

	settingService := service.SettingService{}

	if tgBotToken != "" {
		if err := settingService.SetTgBotToken(tgBotToken); err != nil {
			return fmt.Errorf("error setting Telegram bot token: %w", err)
		}
		logger.Info("Successfully updated Telegram bot token.")
	}

	if tgBotRuntime != "" {
		if err := settingService.SetTgbotRuntime(tgBotRuntime); err != nil {
			return fmt.Errorf("error setting Telegram bot runtime: %w", err)
		}
		logger.Infof("Successfully updated Telegram bot runtime to [%s].", tgBotRuntime)
	}

	if tgBotChatid != "" {
		if err := settingService.SetTgBotChatId(tgBotChatid); err != nil {
			return fmt.Errorf("error setting Telegram bot chat ID: %w", err)
		}
		logger.Info("Successfully updated Telegram bot chat ID.")
	}
	return nil
}

func UpdateSetting(port int, username string, password string, webBasePath string, listenIP string) error {
	if err := ensureDBInitialized(); err != nil {
		return fmt.Errorf("database initialization failed: %w", err)
	}

	settingService := service.SettingService{}
	userService := service.UserService{}

	if port > 0 {
		if err := settingService.SetPort(port); err != nil {
			return fmt.Errorf("failed to set port: %w", err)
		}
		fmt.Printf("Port set successfully: %v\n", port)
	}

	if username != "" || password != "" {
		if err := userService.UpdateFirstUser(username, password); err != nil {
			return fmt.Errorf("failed to update username and password: %w", err)
		}
		fmt.Println("Username and password updated successfully")
	}

	if webBasePath != "" {
		if err := settingService.SetBasePath(webBasePath); err != nil {
			return fmt.Errorf("failed to set base URI path: %w", err)
		}
		fmt.Println("Base URI path set successfully")
	}

	if listenIP != "" {
		if err := settingService.SetListen(listenIP); err != nil {
			return fmt.Errorf("failed to set listen IP: %w", err)
		}
		fmt.Printf("listen %v set successfully\n", listenIP)
	}
	return nil
}

func GetCertificate(getCert bool) error {
	if getCert {
		if err := ensureDBInitialized(); err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		settingService := service.SettingService{}
		certFile, err := settingService.GetCertFile()
		if err != nil {
			fmt.Println("get cert file failed, error info:", err)
		}
		keyFile, err := settingService.GetKeyFile()
		if err != nil {
			fmt.Println("get key file failed, error info:", err)
		}

		fmt.Println("cert:", certFile)
		fmt.Println("key:", keyFile)
	}
	return nil
}

func GetListenIP(getListen bool) error {
	if getListen {
		if err := ensureDBInitialized(); err != nil {
			log.Printf("Failed to initialize database: %v", err)
			return err
		}

		settingService := service.SettingService{}
		ListenIP, err := settingService.GetListen()
		if err != nil {
			log.Printf("Failed to retrieve listen IP: %v", err)
			return err
		}

		fmt.Println("listenIP:", ListenIP)
	}
	return nil
}

func RemoveSecret() error {
	if err := ensureDBInitialized(); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	userService := service.UserService{}

	secretExists, err := userService.CheckSecretExistence()
	if err != nil {
		return fmt.Errorf("error checking secret existence: %w", err)
	}

	if !secretExists {
		fmt.Println("No secret exists to remove.")
		return nil
	}

	if err := userService.RemoveUserSecret(); err != nil {
		return fmt.Errorf("error removing secret: %w", err)
	}

	settingService := service.SettingService{}
	if err := settingService.SetSecretStatus(false); err != nil {
		return fmt.Errorf("error updating secret status: %w", err)
	}

	fmt.Println("Secret removed successfully.")
	return nil
}
