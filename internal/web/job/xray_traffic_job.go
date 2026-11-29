package job

import (
	"x-ui/internal/logger"
	"x-ui/internal/web/service"
)

type XrayTrafficJob struct {
	xrayService     service.XrayService
	inboundService  service.InboundService
	outboundService service.OutboundService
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
		go service.SyncAllEnabledNodes(false)
	}
}
