package job

import (
	"time"

	"x-ui/internal/logger"
	"x-ui/internal/web/service"
)

type XrayTrafficJob struct {
	xrayService     service.XrayService
	inboundService  service.InboundService
	outboundService service.OutboundService
	lastIdleSweep   time.Time
}

func NewXrayTrafficJob() *XrayTrafficJob {
	return new(XrayTrafficJob)
}

func (j *XrayTrafficJob) Run() {
	if !j.xrayService.IsXrayRunning() || j.xrayService.IsXrayRestarting() {
		return
	}
	service.LockTrafficPersist()
	traffics, clientTraffics, err := j.xrayService.GetXrayTraffic()
	if err != nil {
		service.UnlockTrafficPersist()
		return
	}
	if len(traffics) == 0 && len(clientTraffics) == 0 {
		j.xrayService.ClearOnlineClients()
		if !j.lastIdleSweep.IsZero() && time.Since(j.lastIdleSweep) < 15*time.Second {
			service.UnlockTrafficPersist()
			return
		}
	}
	j.lastIdleSweep = time.Now()
	err, needRestart0 := j.inboundService.AddTraffic(traffics, clientTraffics)
	if err != nil {
		logger.Warning("add inbound traffic failed:", err)
	}
	err, needRestart1 := j.outboundService.AddTraffic(traffics, clientTraffics)
	if err != nil {
		logger.Warning("add outbound traffic failed:", err)
	}
	service.UnlockTrafficPersist()

	if needRestart0 || needRestart1 {
		logger.Info("Restarting Xray immediately to disconnect exhausted or expired clients")
		if err := j.xrayService.RestartXray(true); err != nil {
			logger.Error("Failed to restart Xray immediately:", err)
			j.xrayService.SetToNeedRestart()
		}
	}
}
