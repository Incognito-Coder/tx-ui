package job

import (
	"strings"
	"time"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/web/service"
	"x-ui/xray"
)

var autoDeleteDepletedClientsJob *AutoDeleteDepletedClientsJob

type AutoDeleteDepletedClientsJob struct {
	settingService *service.SettingService
	inboundService *service.InboundService
}

func NewAutoDeleteDepletedClientsJob() *AutoDeleteDepletedClientsJob {
	return &AutoDeleteDepletedClientsJob{
		settingService: &service.SettingService{},
		inboundService: &service.InboundService{},
	}
}

func (j *AutoDeleteDepletedClientsJob) Run() {
	autoDeleteDay, err := j.settingService.GetAutoDeleteDay()
	if err != nil {
		logger.Warning("failed to get auto delete day setting:", err)
		return
	}
	if autoDeleteDay <= 0 {
		return
	}

	logger.Debug("AutoDeleteDepletedClientsJob started")
	defer logger.Debug("AutoDeleteDepletedClientsJob finished")

	db := database.GetDB()
	traffics := make([]*xray.ClientTraffic, 0)

	// Get all depleted clients
	err = db.Model(&xray.ClientTraffic{}).
		Where("enable = ? AND reset = ?", false, 0).
		Find(&traffics).Error
	if err != nil {
		logger.Warning("failed to get depleted clients:", err)
		return
	}

	if len(traffics) > 0 {
		emails := make([]string, len(traffics))
		for i, t := range traffics {
			emails[i] = t.Email
		}
		logger.Info("found depleted clients to check for deletion:", strings.Join(emails, ", "))
	}

	expiryLimit := time.Now().Unix()*1000 - int64(autoDeleteDay)*24*60*60*1000

	for _, traffic := range traffics {
		if traffic.ExpiryTime > 0 && traffic.ExpiryTime < expiryLimit {
			inbound, err := j.inboundService.GetInbound(traffic.InboundId)
			if err != nil {
				logger.Warningf("failed to get inbound %v: %v", traffic.InboundId, err)
				continue
			}
			clients, err := j.inboundService.GetClients(inbound)
			if err != nil {
				logger.Warningf("failed to get clients for inbound %v: %v", traffic.InboundId, err)
				continue
			}

			var matched *model.Client
			for i := range clients {
				if clients[i].Email == traffic.Email {
					matched = &clients[i]
					break
				}
			}
			if matched == nil {
				logger.Warningf("failed to get client %v in inbound %v", traffic.Email, traffic.InboundId)
				continue
			}

			clientId := matched.ID
			switch inbound.Protocol {
			case model.Trojan:
				clientId = matched.Password
			case model.Shadowsocks, model.WireGuard, model.AmneziaWG, model.MTProto:
				clientId = matched.Email
			case model.Hysteria:
				clientId = matched.Auth
			}
			if clientId == "" {
				clientId = matched.Email
			}

			_, err = j.inboundService.DelInboundClient(traffic.InboundId, clientId)
			if err != nil {
				logger.Warningf("failed to delete client %v from inbound %v: %v", traffic.Email, traffic.InboundId, err)
			} else {
				logger.Infof("client %v from inbound %v deleted successfully", traffic.Email, traffic.InboundId)
			}
		}
	}
}
