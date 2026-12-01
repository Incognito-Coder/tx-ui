package database

import (
	"os"
	"path/filepath"
	"testing"

	"gorm.io/gorm"
	"x-ui/internal/database/model"
)

func TestValidateSQLiteFile(t *testing.T) {
	dir := t.TempDir()

	// Missing file fails
	if err := validateSQLiteFile(filepath.Join(dir, "missing.db")); err == nil {
		t.Fatalf("expected error for missing sqlite file")
	}

	// Empty / corrupt header file fails
	badPath := filepath.Join(dir, "bad.db")
	if err := os.WriteFile(badPath, []byte("not-a-sqlite-database"), 0600); err != nil {
		t.Fatalf("write bad file: %v", err)
	}
	if err := validateSQLiteFile(badPath); err == nil {
		t.Fatalf("expected error for non-sqlite header")
	}

	// Valid initialized SQLite DB succeeds
	goodPath := filepath.Join(dir, "good.db")
	db, err := gorm.Open(openSQLiteSimple(goodPath), &gorm.Config{})
	if err != nil {
		t.Fatalf("open good sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.Setting{}); err != nil {
		t.Fatalf("automigrate good sqlite: %v", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}

	if err := validateSQLiteFile(goodPath); err != nil {
		t.Fatalf("expected valid sqlite file to pass, got: %v", err)
	}
}

func TestTransferPanelDataPreservesFalseBooleans(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "src.db")
	dstPath := filepath.Join(dir, "dst.db")

	src, err := gorm.Open(openSQLiteSimple(srcPath), &gorm.Config{})
	if err != nil {
		t.Fatalf("open src db: %v", err)
	}
	dst, err := gorm.Open(openSQLiteSimple(dstPath), &gorm.Config{})
	if err != nil {
		t.Fatalf("open dst db: %v", err)
	}
	t.Cleanup(func() {
		if s, err := src.DB(); err == nil {
			_ = s.Close()
		}
		if d, err := dst.DB(); err == nil {
			_ = d.Close()
		}
	})

	if err := src.AutoMigrate(allModels()...); err != nil {
		t.Fatalf("src automigrate: %v", err)
	}
	if err := dst.AutoMigrate(allModels()...); err != nil {
		t.Fatalf("dst automigrate: %v", err)
	}

	// Insert rows whose boolean fields have `gorm:"default:true"` and explicitly set them false in src.
	staffUser := model.User{
		Id:              2,
		Username:        "staff1",
		Password:        "hash1",
		Role:            "staff",
		Permissions:     `["inbounds:read","clients:create"]`,
		AllowedInbounds: "[1]",
		Status:          "active",
	}
	if err := src.Create(&staffUser).Error; err != nil {
		t.Fatalf("create src user: %v", err)
	}
	if err := src.Model(&model.User{}).Where("id = ?", 2).Updates(map[string]interface{}{
		"can_reset_traffic": false,
		"can_view_links":    false,
	}).Error; err != nil {
		t.Fatalf("update src user booleans: %v", err)
	}

	inb := model.Inbound{
		Id:       1,
		UserId:   2,
		Remark:   "edge-vless",
		Port:     443,
		Protocol: "vless",
		Settings: `{"clients":[]}`,
		Tag:      "inbound-443",
		NodeId:   10,
	}
	if err := src.Create(&inb).Error; err != nil {
		t.Fatalf("create src inbound: %v", err)
	}
	if err := src.Model(&model.Inbound{}).Where("id = ?", 1).Update("enable", false).Error; err != nil {
		t.Fatalf("disable src inbound: %v", err)
	}

	node := model.Node{
		Id:               10,
		Name:             "de-edge",
		Address:          "198.51.100.2",
		Port:             62051,
		Token:            "tok",
		UsageCoefficient: 1.5,
		Status:           "offline",
	}
	if err := src.Create(&node).Error; err != nil {
		t.Fatalf("create src node: %v", err)
	}
	if err := src.Model(&model.Node{}).Where("id = ?", 10).Update("enable", false).Error; err != nil {
		t.Fatalf("disable src node: %v", err)
	}

	nc := model.NodeClient{
		Id:    7,
		Email: "alice@example.com",
		SubID: "sub-alice",
		UUID:  "11111111-2222-3333-4444-555555555555",
	}
	if err := src.Create(&nc).Error; err != nil {
		t.Fatalf("create src node client: %v", err)
	}
	if err := src.Model(&model.NodeClient{}).Where("id = ?", 7).Update("enable", false).Error; err != nil {
		t.Fatalf("disable src node client: %v", err)
	}

	link := model.NodeClientLink{
		Id:           1,
		NodeClientId: 7,
		InboundId:    1,
		Flow:         "xtls-rprx-vision",
	}
	if err := src.Create(&link).Error; err != nil {
		t.Fatalf("create src link: %v", err)
	}

	setting := model.Setting{
		Id:    1,
		Key:   "webPort",
		Value: "2053",
	}
	if err := src.Create(&setting).Error; err != nil {
		t.Fatalf("create src setting: %v", err)
	}

	if err := transferPanelData(src, dst); err != nil {
		t.Fatalf("transferPanelData failed: %v", err)
	}

	var gotSetting model.Setting
	if err := dst.First(&gotSetting, 1).Error; err != nil {
		t.Fatalf("dst fetch setting: %v", err)
	}
	if gotSetting.Key != "webPort" || gotSetting.Value != "2053" {
		t.Fatalf("gotSetting mismatch: %+v", gotSetting)
	}

	// Verify false booleans survived gorm:"default:true" tags
	var gotUser model.User
	if err := dst.First(&gotUser, 2).Error; err != nil {
		t.Fatalf("dst fetch user: %v", err)
	}
	if gotUser.CanResetTraffic {
		t.Errorf("gotUser.CanResetTraffic = true, want false")
	}
	if gotUser.CanViewLinks {
		t.Errorf("gotUser.CanViewLinks = true, want false")
	}

	var gotInb model.Inbound
	if err := dst.First(&gotInb, 1).Error; err != nil {
		t.Fatalf("dst fetch inbound: %v", err)
	}
	if gotInb.Enable {
		t.Errorf("gotInb.Enable = true, want false")
	}

	var gotNode model.Node
	if err := dst.First(&gotNode, 10).Error; err != nil {
		t.Fatalf("dst fetch node: %v", err)
	}
	if gotNode.Enable || gotNode.Port != 62051 || gotNode.UsageCoefficient != 1.5 {
		t.Errorf("gotNode mismatch: %+v", gotNode)
	}

	var gotNC model.NodeClient
	if err := dst.First(&gotNC, 7).Error; err != nil {
		t.Fatalf("dst fetch node client: %v", err)
	}
	if gotNC.Enable {
		t.Errorf("gotNC.Enable = true, want false")
	}

	var gotLink model.NodeClientLink
	if err := dst.First(&gotLink, 1).Error; err != nil {
		t.Fatalf("dst fetch link: %v", err)
	}
	if gotLink.Flow != "xtls-rprx-vision" || gotLink.NodeClientId != 7 || gotLink.InboundId != 1 {
		t.Errorf("gotLink mismatch: %+v", gotLink)
	}
}
