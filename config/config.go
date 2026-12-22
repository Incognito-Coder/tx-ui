package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed version
var version string

//go:embed name
var name string

type LogLevel string

const (
	Debug  LogLevel = "debug"
	Info   LogLevel = "info"
	Notice LogLevel = "notice"
	Warn   LogLevel = "warn"
	Error  LogLevel = "error"
)

func GetVersion() string {
	return strings.TrimSpace(version)
}

func GetName() string {
	return strings.TrimSpace(name)
}

func GetLogLevel() LogLevel {
	if IsDebug() {
		return Debug
	}
	logLevel := os.Getenv("XUI_LOG_LEVEL")
	if logLevel == "" {
		return Info
	}
	return LogLevel(logLevel)
}

func IsDebug() bool {
	return os.Getenv("XUI_DEBUG") == "true"
}

func GetBinFolderPath() string {
	binFolderPath := os.Getenv("XUI_BIN_FOLDER")
	if binFolderPath == "" {
		if info, err := os.Stat("bin"); err == nil && info.IsDir() {
			return "bin"
		}
		if exePath, err := os.Executable(); err == nil {
			exeBin := filepath.Join(filepath.Dir(exePath), "bin")
			if info, err := os.Stat(exeBin); err == nil && info.IsDir() {
				return exeBin
			}
		}
		if info, err := os.Stat("/usr/local/x-ui/bin"); err == nil && info.IsDir() {
			return "/usr/local/x-ui/bin"
		}
		binFolderPath = "bin"
	}
	return binFolderPath
}

func GetDBFolderPath() string {
	dbFolderPath := os.Getenv("XUI_DB_FOLDER")
	if dbFolderPath == "" {
		dbFolderPath = "/etc/x-ui"
	}
	return dbFolderPath
}

func GetDBPath() string {
	return filepath.Join(GetDBFolderPath(), GetName()+".db")
}

type DBType string

const (
	DBTypeSQLite   DBType = "sqlite"
	DBTypePostgres DBType = "postgres"
)

func GetDBType() DBType {
	t := strings.ToLower(strings.TrimSpace(os.Getenv("XUI_DB_TYPE")))
	if t == "postgres" || t == "postgresql" || t == "pg" {
		return DBTypePostgres
	}
	return DBTypeSQLite
}

func quotePGParam(v string) string {
	escaped := strings.ReplaceAll(v, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	return "'" + escaped + "'"
}

func GetPostgresDSN() string {
	dsn := os.Getenv("XUI_DB_POSTGRES_DSN")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn != "" {
		return dsn
	}

	host := os.Getenv("XUI_DB_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	port := os.Getenv("XUI_DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("XUI_DB_USER")
	if user == "" {
		user = "postgres"
	}
	password := os.Getenv("XUI_DB_PASSWORD")
	dbname := os.Getenv("XUI_DB_NAME")
	if dbname == "" {
		dbname = "xui"
	}
	sslmode := os.Getenv("XUI_DB_SSLMODE")
	if sslmode == "" {
		sslmode = "disable"
	}
	timezone := os.Getenv("XUI_DB_TIMEZONE")
	if timezone == "" {
		timezone = "UTC"
	} else {
		timezone = strings.TrimSpace(timezone)
		// Environment values are sometimes copied with their surrounding
		// quotes (for example, XUI_DB_TIMEZONE="'UTC'"). Remove those before
		// quotePGParam adds the DSN's required quoting; otherwise PostgreSQL
		// receives the quote characters as part of the timezone name.
		for len(timezone) >= 2 {
			first, last := timezone[0], timezone[len(timezone)-1]
			if (first != '\'' || last != '\'') && (first != '"' || last != '"') {
				break
			}
			timezone = strings.TrimSpace(timezone[1 : len(timezone)-1])
		}
		if timezone == "" {
			timezone = "UTC"
		}
	}

	if password != "" {
		return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
			quotePGParam(host), quotePGParam(port), quotePGParam(user), quotePGParam(password), quotePGParam(dbname), quotePGParam(sslmode), quotePGParam(timezone))
	}
	return fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s TimeZone=%s",
		quotePGParam(host), quotePGParam(port), quotePGParam(user), quotePGParam(dbname), quotePGParam(sslmode), quotePGParam(timezone))
}

func GetLogFolder() string {
	logFolderPath := os.Getenv("XUI_LOG_FOLDER")
	if logFolderPath == "" {
		logFolderPath = "/var/log"
	}
	return logFolderPath
}
