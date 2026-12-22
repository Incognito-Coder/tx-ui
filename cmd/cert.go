package cmd

import (
	"fmt"

	"x-ui/internal/database"
	"x-ui/internal/web/service"

	"github.com/spf13/cobra"
)

var (
	certPublicFile  string
	certPrivateFile string
	certLegacyPub   string
	certLegacyPriv  string
	certReset       bool
)

var certCmd = &cobra.Command{
	Use:           "cert",
	Short:         "Manage SSL certificates",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		defer func() { _ = database.CloseDB() }()
		if certReset {
			return UpdateCert("", "")
		}
		pub := certPublicFile
		if pub == "" {
			pub = certLegacyPub
		}
		priv := certPrivateFile
		if priv == "" {
			priv = certLegacyPriv
		}
		return UpdateCert(pub, priv)
	},
}

func init() {
	rootCmd.AddCommand(certCmd)

	certCmd.Flags().StringVar(&certPublicFile, "cert", "", "Path to public key file")
	certCmd.Flags().StringVar(&certPrivateFile, "key", "", "Path to private key file")
	certCmd.Flags().StringVar(&certLegacyPub, "webCert", "", "Path to public key file (alias)")
	certCmd.Flags().StringVar(&certLegacyPriv, "webCertKey", "", "Path to private key file (alias)")
	certCmd.Flags().BoolVar(&certReset, "reset", false, "Remove certificate")
}

func UpdateCert(publicKey string, privateKey string) error {
	if err := ensureDBInitialized(); err != nil {
		return err
	}

	if (privateKey != "" && publicKey != "") || (privateKey == "" && publicKey == "") {
		settingService := service.SettingService{}
		if err := settingService.SetCertFile(publicKey); err != nil {
			return fmt.Errorf("set certificate public key failed: %w", err)
		}
		fmt.Println("set certificate public key success")

		if err := settingService.SetKeyFile(privateKey); err != nil {
			return fmt.Errorf("set certificate private key failed: %w", err)
		}
		fmt.Println("set certificate private key success")
		return nil
	}
	return fmt.Errorf("both public and private key should be entered")
}
