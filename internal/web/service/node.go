package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/node"
	"x-ui/xray"

	"gorm.io/gorm"
)

type NodeService struct{}

// NodeSummary is a safe public projection of Node exposed to UI views that resolve addresses/names
// without leaking tokens, private keys, or internal templates.
type NodeSummary struct {
	Id               int     `json:"id"`
	Name             string  `json:"name"`
	Address          string  `json:"address"`
	Port             int     `json:"port"`
	UsageCoefficient float64 `json:"usageCoefficient"`
	Enable           bool    `json:"enable"`
	Status           string  `json:"status"`
	XrayVersion      string  `json:"xrayVersion"`
	Up               int64   `json:"up"`
	Down             int64   `json:"down"`
	OnlineCount      int     `json:"onlineCount"`
	PingMs           int64   `json:"pingMs"`
}

func (s *NodeService) GetAllNodes() ([]*model.Node, error) {
	db := database.GetDB()
	nodes := make([]*model.Node, 0)
	err := db.Model(&model.Node{}).Order("id asc").Find(&nodes).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return nodes, nil
}

func (s *NodeService) GetNodeSummaries() ([]*NodeSummary, error) {
	nodes, err := s.GetAllNodes()
	if err != nil {
		return nil, err
	}
	out := make([]*NodeSummary, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, &NodeSummary{
			Id:               n.Id,
			Name:             n.Name,
			Address:          n.Address,
			Port:             n.Port,
			UsageCoefficient: n.UsageCoefficient,
			Enable:           n.Enable,
			Status:           n.Status,
			XrayVersion:      n.XrayVersion,
			Up:               n.Up,
			Down:             n.Down,
			OnlineCount:      n.OnlineCount,
			PingMs:           n.PingMs,
		})
	}
	return out, nil
}

func (s *NodeService) GetNode(id int) (*model.Node, error) {
	db := database.GetDB()
	var n model.Node
	if err := db.Where("id = ?", id).First(&n).Error; err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *NodeService) validateNodeFields(n *model.Node) error {
	n.Name = strings.TrimSpace(n.Name)
	n.Address = strings.TrimSpace(n.Address)
	n.XrayConfigTemplate = strings.TrimSpace(n.XrayConfigTemplate)
	if n.Name == "" {
		return errors.New("node name is required")
	}
	if n.Address == "" {
		return errors.New("node address (IP or domain) is required")
	}
	if n.Port <= 0 || n.Port > 65535 {
		n.Port = 62050
	}
	if n.UsageCoefficient <= 0 {
		n.UsageCoefficient = 1
	}
	if n.XrayConfigTemplate != "" {
		var js map[string]interface{}
		if err := json.Unmarshal([]byte(n.XrayConfigTemplate), &js); err != nil {
			return fmt.Errorf("invalid Xray config template JSON: %w", err)
		}
	}
	return nil
}

func (s *NodeService) CreateNode(n *model.Node) (*model.Node, error) {
	if err := s.validateNodeFields(n); err != nil {
		return nil, err
	}

	if strings.TrimSpace(n.Token) == "" {
		tok, err := node.GenerateNodeToken()
		if err != nil {
			return nil, err
		}
		n.Token = tok
	}

	if strings.TrimSpace(n.Certificate) == "" || strings.TrimSpace(n.PrivateKey) == "" {
		cert, key, err := node.GenerateNodeCertificate(n.Address)
		if err != nil {
			return nil, err
		}
		n.Certificate = cert
		n.PrivateKey = key
	}

	now := time.Now().Unix()
	n.Id = 0
	n.Status = "offline"
	if !n.Enable {
		n.Status = "disabled"
	}
	n.StatusMessage = ""
	n.CreatedAt = now
	n.UpdatedAt = now

	db := database.GetDB()
	if err := db.Create(n).Error; err != nil {
		return nil, err
	}
	if n.Enable {
		MarkNodeDirty(n.Id)
	}
	return n, nil
}

func (s *NodeService) UpdateNode(id int, patch *model.Node) (*model.Node, error) {
	existing, err := s.GetNode(id)
	if err != nil {
		return nil, err
	}

	if err := s.validateNodeFields(patch); err != nil {
		return nil, err
	}

	existing.Name = patch.Name
	existing.Address = patch.Address
	existing.Port = patch.Port
	existing.UsageCoefficient = patch.UsageCoefficient
	existing.Enable = patch.Enable
	existing.UsePanelTemplate = patch.UsePanelTemplate
	existing.XrayConfigTemplate = patch.XrayConfigTemplate
	if strings.TrimSpace(patch.Token) != "" {
		existing.Token = strings.TrimSpace(patch.Token)
	}
	if strings.TrimSpace(patch.Certificate) != "" {
		existing.Certificate = strings.TrimSpace(patch.Certificate)
	}
	if strings.TrimSpace(patch.PrivateKey) != "" {
		existing.PrivateKey = strings.TrimSpace(patch.PrivateKey)
	}
	if !existing.Enable {
		existing.Status = "disabled"
	} else if existing.Status == "disabled" {
		existing.Status = "offline"
	}
	existing.UpdatedAt = time.Now().Unix()

	db := database.GetDB()
	if err := db.Save(existing).Error; err != nil {
		return nil, err
	}

	ResetNodeClientCache(existing.Id)
	if existing.Enable {
		MarkNodeDirty(existing.Id)
		go func(nodeId int) {
			_ = SyncNode(nodeId, false)
		}(existing.Id)
	} else {
		SetNodeOnlineClients(existing.Id, nil)
		go func(nodeId int) {
			_ = StopNode(nodeId)
		}(existing.Id)
	}

	return existing, nil
}

func (s *NodeService) RegenerateCredentials(id int) (*model.Node, error) {
	existing, err := s.GetNode(id)
	if err != nil {
		return nil, err
	}

	tok, err := node.GenerateNodeToken()
	if err != nil {
		return nil, err
	}
	cert, key, err := node.GenerateNodeCertificate(existing.Address)
	if err != nil {
		return nil, err
	}

	existing.Token = tok
	existing.Certificate = cert
	existing.PrivateKey = key
	existing.Status = "offline"
	existing.StatusMessage = "Credentials rotated; re-run install command on remote node"
	existing.UpdatedAt = time.Now().Unix()

	db := database.GetDB()
	if err := db.Save(existing).Error; err != nil {
		return nil, err
	}
	ResetNodeClientCache(existing.Id)
	MarkNodeDirty(existing.Id)
	return existing, nil
}

func (s *NodeService) DeleteNode(id int, force bool) error {
	db := database.GetDB()
	var inboundCount int64
	if err := db.Model(&model.Inbound{}).Where("node_id = ?", id).Count(&inboundCount).Error; err != nil {
		return err
	}
	if inboundCount > 0 && !force {
		return fmt.Errorf("cannot delete node while %d inbound(s) are assigned to it; reassign/delete those inbounds first or use force delete", inboundCount)
	}

	// Best-effort remote stop before removing DB record.
	_ = StopNode(id)

	err := database.ExecWithRetry(3, func() error {
		return db.Transaction(func(tx *gorm.DB) error {
			if force && inboundCount > 0 {
				var ibIds []int
				_ = tx.Model(&model.Inbound{}).Where("node_id = ?", id).Pluck("id", &ibIds).Error
				if len(ibIds) > 0 {
					_ = tx.Where("inbound_id IN ?", ibIds).Delete(&model.NodeClientLink{}).Error
					_ = tx.Where("inbound_id IN ?", ibIds).Delete(&model.InboundClientIps{}).Error
					_ = tx.Where("inbound_id IN ?", ibIds).Delete(&xray.ClientTraffic{}).Error
					if err := tx.Where("node_id = ?", id).Delete(&model.Inbound{}).Error; err != nil {
						return err
					}
				}
			}
			return tx.Where("id = ?", id).Delete(&model.Node{}).Error
		})
	})
	if err != nil {
		return err
	}

	CleanupNodeRuntime(id)
	return nil
}

func (s *NodeService) ResetTraffic(id int) error {
	db := database.GetDB()
	q := db.Model(&model.Node{})
	if id > 0 {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("1 = 1")
	}
	return q.Updates(map[string]interface{}{
		"up":         0,
		"down":       0,
		"updated_at": time.Now().Unix(),
	}).Error
}

func (s *NodeService) AddNodeTraffic(nodeId int, up, down int64) error {
	if nodeId <= 0 || (up == 0 && down == 0) {
		return nil
	}
	LockTrafficPersist()
	defer UnlockTrafficPersist()

	db := database.GetDB()
	return database.ExecWithRetry(3, func() error {
		return db.Model(&model.Node{}).Where("id = ?", nodeId).Updates(map[string]interface{}{
			"up":   gorm.Expr("up + ?", up),
			"down": gorm.Expr("down + ?", down),
		}).Error
	})
}

func (s *NodeService) UpdateNodeStatus(nodeId int, fields map[string]interface{}) error {
	if nodeId <= 0 || len(fields) == 0 {
		return nil
	}
	LockTrafficPersist()
	defer UnlockTrafficPersist()

	db := database.GetDB()
	return database.ExecWithRetry(3, func() error {
		return db.Model(&model.Node{}).Where("id = ?", nodeId).Updates(fields).Error
	})
}

func (s *NodeService) GetDefaultNodeTemplate() string {
	return xrayTemplateConfig
}

// GetInstallDetails builds copy-pasteable POSIX sh setup scripts & manual commands
// supporting both standard Linux (systemd) and OpenWrt (procd, musl) node hosts.
func (s *NodeService) GetInstallDetails(id int) (map[string]interface{}, error) {
	n, err := s.GetNode(id)
	if err != nil {
		return nil, err
	}

	cliCmd := fmt.Sprintf(
		`/usr/local/x-ui/x-ui node --port %d --token "%s" --cert /etc/x-ui/node/node.crt --key /etc/x-ui/node/node.key`,
		n.Port, n.Token,
	)

	installScript := fmt.Sprintf(`cat << 'EOF_NODE' | sh
#!/bin/sh
set -e
mkdir -p /etc/x-ui/node /usr/local

if [ ! -x /usr/local/x-ui/x-ui ]; then
  ARCH=$(uname -m)
  case "$ARCH" in
    x86_64|x64|amd64) XUI_ARCH="amd64" ;;
    i*86|x86) XUI_ARCH="386" ;;
    armv8*|arm64|aarch64) XUI_ARCH="arm64" ;;
    armv7*) XUI_ARCH="armv7" ;;
    armv6*) XUI_ARCH="armv6" ;;
    armv5*) XUI_ARCH="armv5" ;;
    riscv64) XUI_ARCH="riscv64" ;;
    s390x) XUI_ARCH="s390x" ;;
    ppc64le|powerpc64le) XUI_ARCH="ppc64le" ;;
    loongarch64|loong64) XUI_ARCH="loong64" ;;
    mips64el) XUI_ARCH="mips64le" ;;
    mips64) if printf '\1' | od -to1 2>/dev/null | head -n1 | grep -q '001$'; then XUI_ARCH="mips64le"; else XUI_ARCH="mips64"; fi ;;
    mipsel) XUI_ARCH="mipsle" ;;
    mips) if [ -f /etc/openwrt_release ] && grep -qiE "mipsel|ramips|mt7621|mt7620|mt76x8" /etc/openwrt_release 2>/dev/null; then XUI_ARCH="mipsle"; elif printf '\1' | od -to1 2>/dev/null | head -n1 | grep -q '001$'; then XUI_ARCH="mipsle"; else XUI_ARCH="mips"; fi ;;
    *) echo "Unsupported arch: $ARCH"; exit 1 ;;
  esac
  URL="https://github.com/Incognito-Coder/tx-ui/releases/latest/download/x-ui-linux-${XUI_ARCH}.tar.gz"
  TMP="/tmp/x-ui-node-pkg.tar.gz"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL -o "$TMP" "$URL"
  else
    wget -q -O "$TMP" "$URL"
  fi
  tar zxf "$TMP" -C /usr/local/
  rm -f "$TMP"
  chmod +x /usr/local/x-ui/x-ui /usr/local/x-ui/bin/* 2>/dev/null || true
fi

cat << 'CRT_EOF' > /etc/x-ui/node/node.crt
%s
CRT_EOF
cat << 'KEY_EOF' > /etc/x-ui/node/node.key
%s
KEY_EOF
chmod 600 /etc/x-ui/node/node.key

cat << 'ENV_EOF' > /etc/x-ui/x-ui-node.env
XUI_BIN_FOLDER=/usr/local/x-ui/bin
XUI_NODE_LISTEN=0.0.0.0
XUI_NODE_PORT=%d
XUI_NODE_TOKEN=%s
XUI_NODE_CERT=/etc/x-ui/node/node.crt
XUI_NODE_KEY=/etc/x-ui/node/node.key
XUI_NODE_DATA_DIR=/etc/x-ui/node
ENV_EOF
chmod 600 /etc/x-ui/x-ui-node.env

if command -v systemctl >/dev/null 2>&1 && [ -d /etc/systemd/system ]; then
  cat << 'SVC_EOF' > /etc/systemd/system/x-ui-node.service
[Unit]
Description=TX-UI Remote Xray Node Agent
After=network.target

[Service]
Type=simple
WorkingDirectory=/usr/local/x-ui/
EnvironmentFile=/etc/x-ui/x-ui-node.env
ExecStart=/usr/local/x-ui/x-ui node
Restart=on-failure
RestartSec=5s
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
SVC_EOF
  systemctl daemon-reload
  systemctl enable x-ui-node
  systemctl restart x-ui-node
  systemctl status x-ui-node --no-pager -l || true
elif [ -f /etc/rc.common ] || [ -f /etc/openwrt_release ]; then
  cat << 'INIT_EOF' > /etc/init.d/x-ui-node
#!/bin/sh /etc/rc.common
START=99
USE_PROCD=1

start_service() {
  procd_open_instance
  procd_set_param command /usr/local/x-ui/x-ui node
  if [ -f /etc/x-ui/x-ui-node.env ]; then
    set -a
    . /etc/x-ui/x-ui-node.env
    set +a
  fi
  procd_set_param env XUI_BIN_FOLDER="${XUI_BIN_FOLDER:-/usr/local/x-ui/bin}" XUI_NODE_LISTEN="${XUI_NODE_LISTEN:-0.0.0.0}" XUI_NODE_PORT="${XUI_NODE_PORT:-%d}" XUI_NODE_TOKEN="${XUI_NODE_TOKEN}" XUI_NODE_CERT="${XUI_NODE_CERT:-/etc/x-ui/node/node.crt}" XUI_NODE_KEY="${XUI_NODE_KEY:-/etc/x-ui/node/node.key}" XUI_NODE_DATA_DIR="${XUI_NODE_DATA_DIR:-/etc/x-ui/node}"
  procd_set_param respawn
  procd_set_param limits nofile="65536 65536"
  procd_set_param stdout 1
  procd_set_param stderr 1
  procd_close_instance
}
INIT_EOF
  chmod +x /etc/init.d/x-ui-node
  /etc/init.d/x-ui-node enable
  /etc/init.d/x-ui-node restart
fi
echo "TX-UI Node installed and running on port %d!"
EOF_NODE`,
		strings.TrimSpace(n.Certificate),
		strings.TrimSpace(n.PrivateKey),
		n.Port, n.Token,
		n.Port, n.Port,
	)

	return map[string]interface{}{
		"id":            n.Id,
		"name":          n.Name,
		"address":       n.Address,
		"port":          n.Port,
		"token":         n.Token,
		"certificate":   n.Certificate,
		"privateKey":    n.PrivateKey,
		"cliCommand":    cliCmd,
		"installScript": installScript,
	}, nil
}
