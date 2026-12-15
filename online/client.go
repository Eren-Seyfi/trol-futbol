package online

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"

	"futbol/sim"
	"futbol/team"
)

const dialWait = 8 * time.Second

// Packet sunucudan gelen tek mesajdır: ya Message ya da maç görüntüsü.
type Packet struct {
	Message
	State []byte // nil değilse maç görüntüsü
}

// Client sunucuya bağlı bir oyuncudur. Hiçbir yöntemi beklemez; oyun
// döngüsünden rahatça çağrılır.
type Client struct {
	Addr string
	out  chan packet
	stop context.CancelFunc

	mu  sync.Mutex
	in  []Packet
	err error
}

// Dial sunucuya bağlanır; bağlanana kadar bekler.
func Dial(ctx context.Context, addr string, look team.Look) (*Client, error) {
	url, err := URL(addr)
	if err != nil {
		return nil, err
	}
	wait, cancel := context.WithTimeout(ctx, dialWait)
	defer cancel()
	conn, _, err := websocket.Dial(wait, url, nil)
	if err != nil {
		return nil, ErrDial
	}
	conn.SetReadLimit(maxServer)
	ctx, stop := context.WithCancel(context.Background())
	c := &Client{Addr: addr, out: make(chan packet, backlog), stop: stop}
	c.Send(Message{Kind: Hello, Version: Version, Look: &look})
	go c.write(ctx, conn)
	go c.read(ctx, conn)
	return c, nil
}

func (c *Client) write(ctx context.Context, conn *websocket.Conn) {
	defer conn.CloseNow()
	defer c.stop()
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-c.out:
			wait, cancel := context.WithTimeout(ctx, writeWait)
			err := conn.Write(wait, p.kind, p.data)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func (c *Client) read(ctx context.Context, conn *websocket.Conn) {
	defer c.stop()
	for {
		kind, data, err := conn.Read(ctx)
		p := Packet{State: data}
		if err == nil && kind == websocket.MessageText {
			p.State = nil
			err = json.Unmarshal(data, &p.Message)
			p.Rules.Repair()
			for i := range p.Rooms {
				p.Rooms[i].Rules.Repair()
			}
			for _, l := range p.Looks {
				if l != nil {
					l.Repair()
				}
			}
		}
		c.mu.Lock()
		if err != nil {
			c.err = ErrGone
		} else {
			c.in = append(c.in, p)
		}
		c.mu.Unlock()
		if err != nil {
			return
		}
	}
}

func (c *Client) push(p packet) {
	select {
	case c.out <- p:
	default:
		c.stop()
	}
}

func (c *Client) Send(m Message) {
	if data, err := json.Marshal(m); err == nil {
		c.push(packet{websocket.MessageText, data})
	}
}

// Input bu karedeki tuşları yollar.
func (c *Client) Input(in sim.Input) {
	c.push(packet{websocket.MessageBinary, appendInput(nil, in)})
}

// Poll son çağrıdan beri gelenleri verir. Hata, bağlantının koptuğunu
// bildirir; ondan önce gelenler yine de döner.
func (c *Client) Poll() ([]Packet, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := c.in
	c.in = nil
	return list, c.err
}

// Close bağlantıyı kapatır.
func (c *Client) Close() { c.stop() }
