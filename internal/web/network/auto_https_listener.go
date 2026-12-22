package network

import "net"

type AutoHttpsListener struct {
	net.Listener
	allowedDomain string
}

func NewAutoHttpsListener(listener net.Listener, allowedDomain ...string) net.Listener {
	domain := ""
	if len(allowedDomain) > 0 {
		domain = allowedDomain[0]
	}
	return &AutoHttpsListener{
		Listener:      listener,
		allowedDomain: domain,
	}
}

func (l *AutoHttpsListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return NewAutoHttpsConn(conn, l.allowedDomain), nil
}
