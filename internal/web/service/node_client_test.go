package service

import (
	"path/filepath"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
)

func TestClearDevicesClearsHWID(t *testing.T) {
	t.Setenv("XUI_DB_TYPE", "sqlite")
	if err := database.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.CloseDB(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	db := database.GetDB()
	client := model.NodeClient{
		Email:      "device-test@example.com",
		SubID:      "device-test",
		DeviceHWID: "test-hwid",
	}
	if err := db.Create(&client).Error; err != nil {
		t.Fatal(err)
	}
	device := model.ClientDevice{NodeClientId: client.Id, SubID: client.SubID}
	if err := db.Create(&device).Error; err != nil {
		t.Fatal(err)
	}

	if err := new(NodeClientService).ClearDevices(client.Id); err != nil {
		t.Fatalf("clear devices: %v", err)
	}
	var cleared model.NodeClient
	if err := db.First(&cleared, client.Id).Error; err != nil {
		t.Fatal(err)
	}
	if cleared.DeviceHWID != "" {
		t.Fatalf("expected device HWID to be cleared, got %q", cleared.DeviceHWID)
	}
	var count int64
	if err := db.Model(&model.ClientDevice{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected device records to be cleared, got %d", count)
	}
}
