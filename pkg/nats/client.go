package nats

import (
	"fmt"
	"time"

	natsgo "github.com/nats-io/nats.go"
)

type Config struct {
	URL            string
	Name           string
	ConnectTimeout time.Duration
}

type Client struct {
	conn *natsgo.Conn
}

func New(cfg Config) (*Client, error) {
	const op = "pkg.nats.New"

	if cfg.URL == "" {
		return nil, fmt.Errorf("%s: nats url is required", op)
	}

	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}

	opts := []natsgo.Option{
		natsgo.Name(cfg.Name),
		natsgo.Timeout(cfg.ConnectTimeout),
		natsgo.ReconnectWait(time.Second),
		natsgo.MaxReconnects(-1),
	}

	conn, err := natsgo.Connect(cfg.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("%s: connect to nats: %w", op, err)
	}

	return &Client{
		conn: conn,
	}, nil
}

func (c *Client) Conn() *natsgo.Conn {
	return c.conn
}

func (c *Client) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

func (c *Client) IsConnected() bool {
	return c.conn != nil && c.conn.IsConnected()
}
