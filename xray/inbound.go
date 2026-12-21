package xray

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"x-ui/internal/util/json_util"
)

type InboundConfig struct {
	Listen         json_util.RawMessage `json:"listen"` // listen cannot be an empty string
	Port           json_util.RawMessage `json:"port"`
	Protocol       string               `json:"protocol"`
	Settings       json_util.RawMessage `json:"settings"`
	StreamSettings json_util.RawMessage `json:"streamSettings"`
	Tag            string               `json:"tag"`
	Sniffing       json_util.RawMessage `json:"sniffing"`
}

func (c *InboundConfig) Equals(other *InboundConfig) bool {
	if !bytes.Equal(c.Listen, other.Listen) {
		return false
	}
	if !bytes.Equal(c.Port, other.Port) {
		return false
	}
	if c.Protocol != other.Protocol {
		return false
	}
	if !bytes.Equal(c.Settings, other.Settings) {
		return false
	}
	if !bytes.Equal(c.StreamSettings, other.StreamSettings) {
		return false
	}
	if c.Tag != other.Tag {
		return false
	}
	if !bytes.Equal(c.Sniffing, other.Sniffing) {
		return false
	}
	return true
}

// PrimaryPort returns the first listening port in a numeric port or a
// comma-separated port/range string. It is used for the panel's API inbound.
func (c *InboundConfig) PrimaryPort() int {
	if c == nil || len(c.Port) == 0 {
		return 0
	}
	var port int
	if err := json.Unmarshal(c.Port, &port); err == nil {
		return port
	}
	var ports string
	if err := json.Unmarshal(c.Port, &ports); err != nil {
		return 0
	}
	first, _, _ := strings.Cut(ports, ",")
	first, _, _ = strings.Cut(first, "-")
	port, _ = strconv.Atoi(strings.TrimSpace(first))
	return port
}
