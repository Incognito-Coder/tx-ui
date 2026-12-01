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
	Use:   "cert",
	Short: "Manage SSL certificates",
	Run: func(cmd *cobra.Command, args []string) {
		defer func() { _ = database.CloseDB() }()
		if certReset {
			UpdateCert("", "")
			return
		}
		pub := certPublicFile
		if pub == "" {
			pub = certLegacyPub
		}
		priv := certPrivateFile
		if priv == "" {
			priv = certLegacyPriv
		}
		UpdateCert(pub, priv)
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

func UpdateCert(publicKey string, privateKey string) {
	if err := ensureDBInitialized(); err != nil {
		fmt.Println(err)
		return
	}

	if (privateKey != "" && publicKey != "") || (privateKey == "" && publicKey == "") {
		settingService := service.SettingService{}
		err := settingService.SetCertFile(publicKey)
		if err != nil {
			fmt.Println("set certificate public key failed:", err)
		} else {
			fmt.Println("set certificate public key success")
		}

		err = settingService.SetKeyFile(privateKey)
		if err != nil {
			fmt.Println("set certificate private key failed:", err)
		} else {
			fmt.Println("set certificate private key success")
		}
	} else {
		fmt.Println("both public and private key should be entered.")
	}
}
