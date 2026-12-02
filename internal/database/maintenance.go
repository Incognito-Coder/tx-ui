package database

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"

	"x-ui/config"
	"x-ui/internal/database/model"
	"x-ui/internal/util/crypto"
	"x-ui/xray"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBStatus struct {
	Path               string           `json:"path"`
	Size               int64            `json:"size"`
	SizeFormatted      string           `json:"sizeFormatted"`
	WalSize            int64            `json:"walSize"`
	WalSizeFormatted   string           `json:"walSizeFormatted"`
	TotalSize          int64            `json:"totalSize"`
	TotalSizeFormatted string           `json:"totalSizeFormatted"`
	IntegrityCheck     string           `json:"integrityCheck"`
	CorruptedRows      int64            `json:"corruptedRows"`
	Details            map[string]int64 `json:"details"`
}

type CleanResult struct {
	CleanedTraffics int64  `json:"cleanedTraffics"`
	CleanedLinks    int64  `json:"cleanedLinks"`
	CleanedClients  int64  `json:"cleanedClients"`
	CleanedIPs      int64  `json:"cleanedIPs"`
	TotalCleaned    int64  `json:"totalCleaned"`
	Message         string `json:"message"`
}

type VacuumResult struct {
	BeforeSize         int64  `json:"beforeSize"`
	BeforeSizeFormatted string `json:"beforeSizeFormatted"`
	AfterSize          int64  `json:"afterSize"`
	AfterSizeFormatted  string `json:"afterSizeFormatted"`
	ReclaimedBytes     int64  `json:"reclaimedBytes"`
	ReclaimedFormatted string `json:"reclaimedFormatted"`
}

func FormatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func GetCurrentDBPath() string {
	return currentDBPath
}

func GetDBStatus() (*DBStatus, error) {
	status := &DBStatus{
		Path:    currentDBPath,
		Details: make(map[string]int64),
	}

	if config.GetDBType() == config.DBTypePostgres {
		var dbSize int64
		if err := db.Raw("SELECT pg_database_size(current_database());").Scan(&dbSize).Error; err == nil {
			status.Size = dbSize
			status.IntegrityCheck = "ok (PostgreSQL)"
		} else {
			var probe int
			if pingErr := db.Raw("SELECT 1;").Scan(&probe).Error; pingErr != nil {
				status.IntegrityCheck = fmt.Sprintf("Error: %v", pingErr)
			} else {
				status.IntegrityCheck = "ok (PostgreSQL)"
			}
		}
		status.TotalSize = status.Size
		status.SizeFormatted = FormatBytes(status.Size)
		status.TotalSizeFormatted = FormatBytes(status.TotalSize)
	} else {
		if currentDBPath != "" {
			if fi, err := os.Stat(currentDBPath); err == nil {
				status.Size = fi.Size()
			}
			walPath := currentDBPath + "-wal"
			if fi, err := os.Stat(walPath); err == nil {
				status.WalSize = fi.Size()
			}
		}

		status.TotalSize = status.Size + status.WalSize
		status.SizeFormatted = FormatBytes(status.Size)
		status.WalSizeFormatted = FormatBytes(status.WalSize)
		status.TotalSizeFormatted = FormatBytes(status.TotalSize)

		// Run PRAGMA integrity_check
		var integrityResult string
		err := db.Raw("PRAGMA integrity_check(1);").Scan(&integrityResult).Error
		if err != nil {
			status.IntegrityCheck = fmt.Sprintf("Error: %v", err)
		} else if integrityResult == "" {
			status.IntegrityCheck = "ok"
		} else {
			status.IntegrityCheck = integrityResult
		}
	}

	// Scan corrupted / orphaned rows
	counts, err := ScanCorruptedRows()
	if err == nil {
		status.Details = counts
		for _, count := range counts {
			status.CorruptedRows += count
		}
	}

	return status, nil
}

func Optimize() error {
	if config.GetDBType() == config.DBTypePostgres {
		return ExecWithRetry(5, func() error {
			return db.Exec("ANALYZE;").Error
		})
	}
	return ExecWithRetry(5, func() error {
		if err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error; err != nil {
			return err
		}
		if err := db.Exec("PRAGMA optimize;").Error; err != nil {
			return err
		}
		if err := db.Exec("ANALYZE;").Error; err != nil {
			return err
		}
		return db.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error
	})
}

func Vacuum() (*VacuumResult, error) {
	res := &VacuumResult{}

	if config.GetDBType() == config.DBTypePostgres {
		var beforeSize int64
		_ = db.Raw("SELECT pg_database_size(current_database());").Scan(&beforeSize)
		res.BeforeSize = beforeSize
		res.BeforeSizeFormatted = FormatBytes(beforeSize)

		err := ExecWithRetry(5, func() error {
			return db.Exec("VACUUM;").Error
		})
		if err != nil {
			return nil, err
		}

		var afterSize int64
		_ = db.Raw("SELECT pg_database_size(current_database());").Scan(&afterSize)
		res.AfterSize = afterSize
		res.AfterSizeFormatted = FormatBytes(afterSize)

		if beforeSize > afterSize {
			res.ReclaimedBytes = beforeSize - afterSize
		}
		res.ReclaimedFormatted = FormatBytes(res.ReclaimedBytes)
		return res, nil
	}

	// Measure sizes before
	if currentDBPath != "" {
		if fi, err := os.Stat(currentDBPath); err == nil {
			res.BeforeSize += fi.Size()
		}
		if fi, err := os.Stat(currentDBPath + "-wal"); err == nil {
			res.BeforeSize += fi.Size()
		}
	}
	res.BeforeSizeFormatted = FormatBytes(res.BeforeSize)

	err := ExecWithRetry(5, func() error {
		_ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error
		if err := db.Exec("VACUUM;").Error; err != nil {
			return err
		}
		return db.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error
	})
	if err != nil {
		return nil, err
	}

	// Measure sizes after
	if currentDBPath != "" {
		if fi, err := os.Stat(currentDBPath); err == nil {
			res.AfterSize += fi.Size()
		}
		if fi, err := os.Stat(currentDBPath + "-wal"); err == nil {
			res.AfterSize += fi.Size()
		}
	}
	res.AfterSizeFormatted = FormatBytes(res.AfterSize)
	if res.BeforeSize >= res.AfterSize {
		res.ReclaimedBytes = res.BeforeSize - res.AfterSize
	}
	res.ReclaimedFormatted = FormatBytes(res.ReclaimedBytes)

	return res, nil
}

func ScanCorruptedRows() (map[string]int64, error) {
	counts := make(map[string]int64)

	// 1. Orphaned client_traffics: missing inbound or empty email
	var orphanedTraffics int64
	db.Model(&xray.ClientTraffic{}).
		Where("TRIM(email) = '' OR email IS NULL OR (inbound_id > 0 AND inbound_id NOT IN (SELECT id FROM inbounds))").
		Count(&orphanedTraffics)
	counts["orphaned_traffics"] = orphanedTraffics

	// 2. Orphaned node_client_links: missing node client or missing inbound
	var orphanedLinks int64
	db.Model(&model.NodeClientLink{}).
		Where("node_client_id NOT IN (SELECT id FROM node_clients) OR inbound_id NOT IN (SELECT id FROM inbounds)").
		Count(&orphanedLinks)
	counts["orphaned_links"] = orphanedLinks

	// 3. Duplicate node_client_links
	var duplicateLinks int64
	db.Model(&model.NodeClientLink{}).
		Where("id NOT IN (SELECT MIN(id) FROM node_client_links GROUP BY node_client_id, inbound_id)").
		Count(&duplicateLinks)
	counts["duplicate_links"] = duplicateLinks

	// 4. Corrupted node_clients: empty email
	var corruptedClients int64
	db.Model(&model.NodeClient{}).
		Where("TRIM(email) = '' OR email IS NULL").
		Count(&corruptedClients)
	counts["corrupted_clients"] = corruptedClients

	// 5. Corrupted/orphaned inbound_client_ips: empty email or orphan
	var corruptedIPs int64
	db.Model(&model.InboundClientIps{}).
		Where("TRIM(client_email) = '' OR client_email IS NULL").
		Count(&corruptedIPs)
	counts["corrupted_ips"] = corruptedIPs

	// 6. Ghost client_traffics: records whose email does not belong to any valid client
	ghostTraffics := countGhostTraffics()
	counts["ghost_traffics"] = ghostTraffics

	return counts, nil
}

func countGhostTraffics() int64 {
	validEmails := collectAllValidEmails()
	if len(validEmails) == 0 {
		return 0
	}

	var count int64
	// In SQLite, query traffics where email not in validEmails
	var traffics []xray.ClientTraffic
	if err := db.Select("id, email").Find(&traffics).Error; err != nil {
		return 0
	}

	for _, t := range traffics {
		trimmed := strings.ToLower(strings.TrimSpace(t.Email))
		if trimmed != "" && !validEmails[trimmed] {
			count++
		}
	}
	return count
}

func collectAllValidEmails() map[string]bool {
	valid := make(map[string]bool)

	// From node_clients
	var ncEmails []string
	db.Model(&model.NodeClient{}).Pluck("email", &ncEmails)
	for _, e := range ncEmails {
		trimmed := strings.ToLower(strings.TrimSpace(e))
		if trimmed != "" {
			valid[trimmed] = true
		}
	}

	// From inbounds settings JSON
	var inbounds []model.Inbound
	db.Select("id, settings").Find(&inbounds)
	for _, ib := range inbounds {
		if ib.Settings == "" {
			continue
		}
		var settings map[string]any
		if err := json.Unmarshal([]byte(ib.Settings), &settings); err != nil {
			continue
		}
		for _, key := range []string{"clients", "peers"} {
			if list, ok := settings[key].([]any); ok {
				for _, item := range list {
					if c, ok := item.(map[string]any); ok {
						if em, ok := c["email"].(string); ok {
							trimmed := strings.ToLower(strings.TrimSpace(em))
							if trimmed != "" {
								valid[trimmed] = true
							}
						}
					}
				}
			}
		}
	}

	return valid
}

func CleanCorruptedRows() (*CleanResult, error) {
	result := &CleanResult{}

	err := ExecWithRetry(5, func() error {
		return db.Transaction(func(tx *gorm.DB) error {
			// 1. Delete client_traffics with empty email or invalid inbound
			res1 := tx.Where("TRIM(email) = '' OR email IS NULL OR (inbound_id > 0 AND inbound_id NOT IN (SELECT id FROM inbounds))").
				Delete(&xray.ClientTraffic{})
			if res1.Error != nil {
				return res1.Error
			}
			result.CleanedTraffics += res1.RowsAffected

			// 2. Fix broken node_client_id references in client_traffics
			_ = tx.Model(&xray.ClientTraffic{}).
				Where("node_client_id IS NOT NULL AND node_client_id > 0 AND node_client_id NOT IN (SELECT id FROM node_clients)").
				Update("node_client_id", nil).Error

			// 3. Delete ghost client_traffics (not in any inbound settings or node_clients)
			validEmails := collectAllValidEmails()
			if len(validEmails) > 0 {
				var allTraffics []xray.ClientTraffic
				if err := tx.Select("id, email").Find(&allTraffics).Error; err == nil {
					var ghostIds []int
					for _, t := range allTraffics {
						trimmed := strings.ToLower(strings.TrimSpace(t.Email))
						if trimmed != "" && !validEmails[trimmed] {
							ghostIds = append(ghostIds, t.Id)
						}
					}
					if len(ghostIds) > 0 {
						resG := tx.Where("id IN ?", ghostIds).Delete(&xray.ClientTraffic{})
						if resG.Error == nil {
							result.CleanedTraffics += resG.RowsAffected
						}
					}
				}
			}

			// 4. Delete orphaned node_client_links
			res2 := tx.Where("node_client_id NOT IN (SELECT id FROM node_clients) OR inbound_id NOT IN (SELECT id FROM inbounds)").
				Delete(&model.NodeClientLink{})
			if res2.Error != nil {
				return res2.Error
			}
			result.CleanedLinks += res2.RowsAffected

			// 5. Delete duplicate node_client_links
			res3 := tx.Where("id NOT IN (SELECT MIN(id) FROM node_client_links GROUP BY node_client_id, inbound_id)").
				Delete(&model.NodeClientLink{})
			if res3.Error != nil {
				return res3.Error
			}
			result.CleanedLinks += res3.RowsAffected

			// 6. Delete corrupted node_clients (empty email)
			res4 := tx.Where("TRIM(email) = '' OR email IS NULL").
				Delete(&model.NodeClient{})
			if res4.Error != nil {
				return res4.Error
			}
			result.CleanedClients += res4.RowsAffected

			// 7. Delete orphaned / empty inbound_client_ips
			res5 := tx.Where("TRIM(client_email) = '' OR client_email IS NULL").
				Delete(&model.InboundClientIps{})
			if res5.Error != nil {
				return res5.Error
			}
			result.CleanedIPs += res5.RowsAffected

			// Delete IPs whose email is neither in client_traffics nor node_clients
			if len(validEmails) > 0 {
				var allIps []model.InboundClientIps
				if err := tx.Select("id, client_email").Find(&allIps).Error; err == nil {
					var orphanIpIds []int
					for _, ip := range allIps {
						trimmed := strings.ToLower(strings.TrimSpace(ip.ClientEmail))
						if trimmed != "" && !validEmails[trimmed] {
							orphanIpIds = append(orphanIpIds, ip.Id)
						}
					}
					if len(orphanIpIds) > 0 {
						resOrphIP := tx.Where("id IN ?", orphanIpIds).Delete(&model.InboundClientIps{})
						if resOrphIP.Error == nil {
							result.CleanedIPs += resOrphIP.RowsAffected
						}
					}
				}
			}

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	result.TotalCleaned = result.CleanedTraffics + result.CleanedLinks + result.CleanedClients + result.CleanedIPs
	result.Message = fmt.Sprintf("Successfully cleaned %d corrupted/orphaned rows (%d traffic, %d links, %d clients, %d IPs)",
		result.TotalCleaned, result.CleanedTraffics, result.CleanedLinks, result.CleanedClients, result.CleanedIPs)

	// Checkpoint WAL after cleanup if SQLite
	if config.GetDBType() != config.DBTypePostgres {
		_ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error
	}

	return result, nil
}

func FactoryReset() error {
	return ExecWithRetry(5, func() error {
		return db.Transaction(func(tx *gorm.DB) error {
			// 1. Delete all client traffic records
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&xray.ClientTraffic{}).Error; err != nil {
				return err
			}
			// 2. Delete all outbound traffics
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.OutboundTraffics{}).Error; err != nil {
				return err
			}
			// 3. Delete all inbound client IPs
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.InboundClientIps{}).Error; err != nil {
				return err
			}
			// 4. Delete all node client links and node clients
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.NodeClientLink{}).Error; err != nil {
				return err
			}
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.NodeClient{}).Error; err != nil {
				return err
			}
			// 5. Delete all client devices
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.ClientDevice{}).Error; err != nil {
				return err
			}
			// 6. Delete all inbounds
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.Inbound{}).Error; err != nil {
				return err
			}
			// 7. Delete all settings
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.Setting{}).Error; err != nil {
				return err
			}
			// 8. Delete all seeders
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.HistoryOfSeeders{}).Error; err != nil {
				return err
			}
			// 9. Delete all users
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(&model.User{}).Error; err != nil {
				return err
			}

			// 10. Re-create default admin user
			hashedPassword, err := crypto.HashPasswordAsBcrypt(defaultPassword)
			if err != nil {
				return err
			}

			defaultAdmin := &model.User{
				Username:        defaultUsername,
				Password:        hashedPassword,
				LoginSecret:     defaultSecret,
				Role:            "admin",
				Permissions:     "*",
				AllowedInbounds: "*",
				CanResetTraffic: true,
				Status:          "active",
			}
			if err := tx.Create(defaultAdmin).Error; err != nil {
				return err
			}

			// 11. Mark password hash seeder as completed
			hashSeeder := &model.HistoryOfSeeders{
				SeederName: "UserPasswordHash",
			}
			return tx.Create(hashSeeder).Error
		})
	})
}

const migrationBatchSize = 200

func copyTableBatch[T any](src, dst *gorm.DB, name string, transform func([]T), omitFields ...string) error {
	var rows []T
	if err := src.Find(&rows).Error; err != nil {
		return fmt.Errorf("failed to read %s: %w", name, err)
	}
	if len(rows) == 0 {
		return nil
	}
	if transform != nil {
		transform(rows)
	}

	// Build explicit column->value maps via GORM schema so fields with `gorm:"default:true"`
	// (such as Enable, CanResetTraffic, CanViewLinks) preserve explicit `false` zero values
	// instead of falling back to SQL column defaults during struct INSERT.
	var sample T
	stmt := &gorm.Statement{DB: dst}
	if err := stmt.Parse(&sample); err != nil {
		return fmt.Errorf("failed to parse schema for %s: %w", name, err)
	}
	omitSet := make(map[string]struct{}, len(omitFields))
	for _, f := range omitFields {
		omitSet[f] = struct{}{}
	}
	ctx := context.Background()
	rowMaps := make([]map[string]interface{}, 0, len(rows))
	for i := range rows {
		rv := reflect.ValueOf(&rows[i]).Elem()
		m := make(map[string]interface{}, len(stmt.Schema.Fields))
		for _, field := range stmt.Schema.Fields {
			if field.DBName == "" {
				continue
			}
			if _, skip := omitSet[field.Name]; skip {
				continue
			}
			if _, skip := omitSet[field.DBName]; skip {
				continue
			}
			val, _ := field.ValueOf(ctx, rv)
			m[field.DBName] = val
		}
		rowMaps = append(rowMaps, m)
	}
	for start := 0; start < len(rowMaps); start += migrationBatchSize {
		end := start + migrationBatchSize
		if end > len(rowMaps) {
			end = len(rowMaps)
		}
		if err := dst.Table(stmt.Schema.Table).Create(rowMaps[start:end]).Error; err != nil {
			return fmt.Errorf("failed to write %s: %w", name, err)
		}
	}
	return nil
}

func transferPanelData(src, dst *gorm.DB) error {
	if err := copyTableBatch(src, dst, "users", func(users []model.User) {
		for i := range users {
			if users[i].Role == "" {
				users[i].Role = "admin"
			}
			if users[i].Status == "" {
				users[i].Status = "active"
			}
			if users[i].Permissions == "" && users[i].Role == "admin" {
				users[i].Permissions = "*"
			}
			if users[i].AllowedInbounds == "" && users[i].Role == "admin" {
				users[i].AllowedInbounds = "*"
			}
		}
	}); err != nil {
		return err
	}

	var userCount int64
	if err := dst.Model(&model.User{}).Count(&userCount).Error; err != nil {
		return fmt.Errorf("failed to verify users count: %w", err)
	}
	if userCount == 0 {
		hashedPassword, err := crypto.HashPasswordAsBcrypt(defaultPassword)
		if err != nil {
			return fmt.Errorf("failed to hash default password: %w", err)
		}
		defaultAdmin := &model.User{
			Username:        defaultUsername,
			Password:        hashedPassword,
			LoginSecret:     defaultSecret,
			Role:            "admin",
			Permissions:     "*",
			AllowedInbounds: "*",
			CanResetTraffic: true,
			CanViewLinks:    true,
			Status:          "active",
		}
		if err := dst.Create(defaultAdmin).Error; err != nil {
			return fmt.Errorf("failed to create fallback admin user: %w", err)
		}
	}

	if err := copyTableBatch[model.Node](src, dst, "nodes", nil); err != nil {
		return err
	}
	if err := copyTableBatch[model.Inbound](src, dst, "inbounds", nil, "ClientStats"); err != nil {
		return err
	}
	if err := copyTableBatch[model.Setting](src, dst, "settings", nil); err != nil {
		return err
	}
	if err := copyTableBatch[model.OutboundTraffics](src, dst, "outbound_traffics", nil); err != nil {
		return err
	}
	if err := copyTableBatch[model.InboundClientIps](src, dst, "inbound_client_ips", nil); err != nil {
		return err
	}
	if err := copyTableBatch[xray.ClientTraffic](src, dst, "client_traffics", nil); err != nil {
		return err
	}
	if err := copyTableBatch[model.HistoryOfSeeders](src, dst, "history_of_seeders", nil); err != nil {
		return err
	}
	if err := copyTableBatch[model.NodeClient](src, dst, "node_clients", nil); err != nil {
		return err
	}
	if err := copyTableBatch[model.NodeClientLink](src, dst, "node_client_links", nil); err != nil {
		return err
	}
	if err := copyTableBatch[model.ClientDevice](src, dst, "client_devices", nil); err != nil {
		return err
	}
	return nil
}

func validateSQLiteFile(sqlitePath string) error {
	f, err := os.Open(sqlitePath)
	if err != nil {
		return fmt.Errorf("failed to open source sqlite file: %w", err)
	}
	defer f.Close()
	ok, err := IsSQLiteDB(f)
	if err != nil {
		return fmt.Errorf("failed to inspect source sqlite file: %w", err)
	}
	if !ok {
		return fmt.Errorf("%s is not a valid SQLite database file", sqlitePath)
	}
	return nil
}

func ImportSQLiteToPostgres(sqlitePath string) error {
	if db == nil {
		return fmt.Errorf("target PostgreSQL database is not initialized")
	}
	if err := validateSQLiteFile(sqlitePath); err != nil {
		return err
	}

	c := &gorm.Config{Logger: logger.Discard}
	srcDB, err := gorm.Open(openSQLiteSimple(sqlitePath), c)
	if err != nil {
		return fmt.Errorf("failed to open source sqlite database: %w", err)
	}
	srcSql, err := srcDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sqlite handle: %w", err)
	}
	defer srcSql.Close()

	// Ensure older SQLite schemas have any newly added columns populated with defaults before copy.
	for _, m := range allModels() {
		if err := srcDB.AutoMigrate(m); err != nil {
			return fmt.Errorf("failed to prepare source sqlite schema: %w", err)
		}
	}
	_ = srcDB.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error

	return ExecWithRetry(5, func() error {
		return db.Transaction(func(tx *gorm.DB) error {
			// Clear existing destination rows in reverse dependency order.
			deleteOrder := []interface{}{
				&model.ClientDevice{},
				&model.NodeClientLink{},
				&model.NodeClient{},
				&xray.ClientTraffic{},
				&model.InboundClientIps{},
				&model.OutboundTraffics{},
				&model.Inbound{},
				&model.Node{},
				&model.Setting{},
				&model.HistoryOfSeeders{},
				&model.User{},
			}
			for _, m := range deleteOrder {
				if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("1 = 1").Delete(m).Error; err != nil {
					return fmt.Errorf("failed to clear target table: %w", err)
				}
			}

			if err := transferPanelData(srcDB, tx); err != nil {
				return err
			}

			// Sync serial sequences in PostgreSQL when applicable.
			tablesWithSeq := []string{
				"users", "inbounds", "settings", "client_traffics",
				"outbound_traffics", "inbound_client_ips", "history_of_seeders",
				"node_clients", "node_client_links", "client_devices", "nodes",
			}
			for _, t := range tablesWithSeq {
				if err := tx.Exec(fmt.Sprintf(
					"SELECT CASE WHEN pg_get_serial_sequence('%s', 'id') IS NOT NULL THEN setval(pg_get_serial_sequence('%s', 'id'), coalesce(max(id), 1), max(id) IS NOT NULL) END FROM \"%s\";",
					t, t, t,
				)).Error; err != nil {
					return fmt.Errorf("failed to sync sequence for %s: %w", t, err)
				}
			}
			return nil
		})
	})
}

func ExportPostgresToSQLite(targetPath string) error {
	if db == nil {
		return fmt.Errorf("source PostgreSQL database is not initialized")
	}

	tmpPath := targetPath + ".migrating"
	cleanupTemp := func() {
		_ = os.Remove(tmpPath)
		_ = os.Remove(tmpPath + "-wal")
		_ = os.Remove(tmpPath + "-shm")
	}
	cleanupTemp()

	success := false
	defer func() {
		if !success {
			cleanupTemp()
		}
	}()

	c := &gorm.Config{Logger: logger.Discard}
	dstDB, err := gorm.Open(openSQLiteSimple(tmpPath), c)
	if err != nil {
		return fmt.Errorf("failed to create staging sqlite database: %w", err)
	}
	dstSql, err := dstDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get staging sqlite handle: %w", err)
	}

	for _, m := range allModels() {
		if err := dstDB.AutoMigrate(m); err != nil {
			_ = dstSql.Close()
			return fmt.Errorf("failed to auto-migrate table in export: %w", err)
		}
	}

	if err := dstDB.Transaction(func(tx *gorm.DB) error {
		return transferPanelData(db, tx)
	}); err != nil {
		_ = dstSql.Close()
		return err
	}

	_ = dstDB.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error
	if err := dstSql.Close(); err != nil {
		return fmt.Errorf("failed to close staging sqlite database: %w", err)
	}

	_ = os.Remove(targetPath + "-wal")
	_ = os.Remove(targetPath + "-shm")
	_ = os.Remove(targetPath)
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("failed to finalize sqlite export file: %w", err)
	}
	success = true
	return nil
}
