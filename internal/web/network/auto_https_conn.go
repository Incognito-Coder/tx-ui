package network

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type AutoHttpsConn struct {
	net.Conn

	allowedDomain string
	reader        *bufio.Reader
	redirected    bool

	readRequestOnce sync.Once
}

func NewAutoHttpsConn(conn net.Conn, allowedDomain ...string) net.Conn {
	domain := ""
	if len(allowedDomain) > 0 {
		domain = normalizeAutoHttpsHost(allowedDomain[0])
	}
	return &AutoHttpsConn{
		Conn:          conn,
		allowedDomain: domain,
	}
}

func normalizeAutoHttpsHost(raw string) string {
	host := strings.TrimSpace(raw)
	if host == "" {
		return ""
	}
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	return strings.ToLower(host)
}

func (c *AutoHttpsConn) isSafeRedirectHost(rawHost string) bool {
	if rawHost == "" || strings.ContainsAny(rawHost, " \t\r\n/@\\") {
		return false
	}
	if c.allowedDomain == "" {
		return true
	}
	return normalizeAutoHttpsHost(rawHost) == c.allowedDomain
}

func (c *AutoHttpsConn) readRequest() bool {
	_ = c.Conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	c.reader = bufio.NewReader(c.Conn)
	firstByte, err := c.reader.Peek(1)
	if err != nil {
		_ = c.Conn.SetReadDeadline(time.Time{})
		c.Close()
		c.redirected = true
		return true
	}
	if firstByte[0] == 0x16 { // TLS handshake record
		_ = c.Conn.SetReadDeadline(time.Time{})
		return false
	}
	request, err := http.ReadRequest(c.reader)
	_ = c.Conn.SetReadDeadline(time.Time{})
	if err != nil || !c.isSafeRedirectHost(request.Host) {
		c.Close()
		c.redirected = true
		return true
	}
	reqURI := request.RequestURI
	if !strings.HasPrefix(reqURI, "/") || strings.HasPrefix(reqURI, "//") || strings.ContainsAny(reqURI, "\r\n") {
		reqURI = "/"
	}
	resp := http.Response{
		Header: http.Header{},
	}
	resp.StatusCode = http.StatusTemporaryRedirect
	location := fmt.Sprintf("https://%v%v", request.Host, reqURI)
	resp.Header.Set("Location", location)
	_ = resp.Write(c.Conn)
	c.Close()
	c.redirected = true
	return true
}

func (c *AutoHttpsConn) Read(buf []byte) (int, error) {
	c.readRequestOnce.Do(func() {
		c.readRequest()
	})

	if c.redirected {
		return 0, net.ErrClosed
	}
	if c.reader != nil {
		return c.reader.Read(buf)
	}

	return c.Conn.Read(buf)
}
