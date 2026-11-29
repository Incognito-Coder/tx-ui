package job

import (
	"x-ui/internal/web/service"
)

type NodeMonitorJob struct{}

func NewNodeMonitorJob() *NodeMonitorJob {
	return &NodeMonitorJob{}
}

func (j *NodeMonitorJob) Run() {
	service.PollAllNodes()
}
