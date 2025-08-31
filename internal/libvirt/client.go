package libvirt

import (
	"fmt"
	"sync"
	
	"libvirt.org/go/libvirt"
)

type Client struct {
	conn *libvirt.Connect
	uri  string
	mu   sync.Mutex
}

func NewClient(uri string) (*Client, error) {
	conn, err := libvirt.NewConnect(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to libvirt: %w", err)
	}
	
	return &Client{
		conn: conn,
		uri:  uri,
	}, nil
}

func (c *Client) GetConnection() *libvirt.Connect {
	return c.conn
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if c.conn != nil {
		_, err := c.conn.Close()
		c.conn = nil
		return err
	}
	return nil
}

func (c *Client) IsAlive() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if c.conn == nil {
		return false
	}
	
	alive, err := c.conn.IsAlive()
	return err == nil && alive
}

func (c *Client) Reconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if c.conn != nil {
		c.conn.Close()
	}
	
	conn, err := libvirt.NewConnect(c.uri)
	if err != nil {
		return fmt.Errorf("failed to reconnect to libvirt: %w", err)
	}
	
	c.conn = conn
	return nil
}

// DomainStateToString converte estado do domínio para string
func DomainStateToString(state libvirt.DomainState) string {
	switch state {
	case libvirt.DOMAIN_NOSTATE:
		return "nostate"
	case libvirt.DOMAIN_RUNNING:
		return "running"
	case libvirt.DOMAIN_BLOCKED:
		return "blocked"
	case libvirt.DOMAIN_PAUSED:
		return "paused"
	case libvirt.DOMAIN_SHUTDOWN:
		return "shutdown"
	case libvirt.DOMAIN_SHUTOFF:
		return "shutoff"
	case libvirt.DOMAIN_CRASHED:
		return "crashed"
	default:
		return "unknown"
	}
}
