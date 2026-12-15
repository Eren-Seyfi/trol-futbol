package online

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"

	"futbol/sim"
	"futbol/team"
)

const (
	step       = time.Second / 60
	backlog    = 180 // gönderilmeyi bekleyen en çok mesaj (3 sn); aşan kopar
	maxCatchUp = 15  // bilgisayar takılınca bir seferde en çok bu kadar adım

	helloWait = 10 * time.Second
	writeWait = 10 * time.Second
	pingEvery = 4 * time.Second
	pingWait  = 8 * time.Second
)

// Server odaları tutar ve maçları oynatır.
type Server struct {
	id       uint64 // aynı sunucu iki yoldan bulununca tek sayılsın diye
	maxRooms int
	maxUsers int

	mu     sync.Mutex // aşağıdakilerin ve bütün oda ile oyuncuların kilidi
	rooms  map[int]*room
	users  map[*user]bool
	next   int
	closed bool

	port   int
	http   *http.Server
	finder *net.UDPConn
}

type user struct {
	look team.Look
	out  chan packet
	gone context.CancelFunc
	room *room
	slot int
	in   sim.Input
}

// packet gönderilecek tek mesajdır.
type packet struct {
	kind websocket.MessageType
	data []byte
}

type room struct {
	id    int
	rules sim.Rules
	users [2]*user
	ready [2]bool
	match *sim.Match // oynanmıyorsa nil
	stop  chan struct{}
}

// NewServer en çok maxRooms odalı bir sunucu kurar.
func NewServer(maxRooms int) *Server {
	return &Server{id: rand.Uint64(), maxRooms: maxRooms, maxUsers: maxRooms*4 + 16, rooms: map[int]*room{}, users: map[*user]bool{}}
}

// Listen kapıyı açar ve oyuncuları beklemeye başlar. Kapı doluysa ve strict
// değilse boş bir kapı seçilir. pages nil değilse oyunun web sürümü de aynı
// kapıdan verilir.
func (s *Server) Listen(port int, strict bool, pages http.Handler) error {
	l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil && !strict {
		l, err = net.Listen("tcp", ":0")
	}
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle(path, s)
	if pages != nil {
		mux.Handle("/", pages)
	}
	s.port = l.Addr().(*net.TCPAddr).Port
	s.http = &http.Server{Handler: mux, ReadHeaderTimeout: helloWait}
	go s.http.Serve(l)
	s.answerFinders()
	return nil
}

// Addr sunucunun bu bilgisayardan bağlanılacak adresidir.
func (s *Server) Addr() string { return net.JoinHostPort("127.0.0.1", strconv.Itoa(s.port)) }

func (s *Server) Port() int { return s.port }

// Close herkesin bağlantısını keser.
func (s *Server) Close() {
	s.mu.Lock()
	s.closed = true
	for u := range s.users {
		u.gone()
	}
	for _, r := range s.rooms {
		r.halt()
	}
	s.mu.Unlock()
	if s.http != nil {
		s.http.Close()
	}
	if s.finder != nil {
		s.finder.Close()
	}
}

// ServeHTTP bir oyuncunun bağlantısıdır. Giriş ya da çerez olmadığı için
// başka bir sayfadan açılan web sürümü de bağlanabilir.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true, CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxClient)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	u := &user{out: make(chan packet, backlog), gone: cancel}
	if note := s.greet(ctx, conn, u); note != "" {
		data, _ := json.Marshal(Message{Kind: Refuse, Note: note})
		ctx, cancel := context.WithTimeout(ctx, writeWait)
		defer cancel()
		conn.Write(ctx, websocket.MessageText, data)
		conn.Close(websocket.StatusPolicyViolation, "")
		return
	}
	defer s.remove(u)
	go u.write(ctx, conn)
	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			if in, ok := readInput(data); ok {
				s.mu.Lock()
				in.Trick = in.Trick || u.in.Trick
				in.Sub = in.Sub || u.in.Sub
				in.Pass = in.Pass || u.in.Pass // iki adım arasında basılan pas kaybolmasın
				u.in = in
				s.mu.Unlock()
			}
			continue
		}
		var m Message
		if json.Unmarshal(data, &m) != nil {
			return
		}
		s.handle(u, m)
	}
}

// greet oyuncuyu tanır; kabul edilmezse nedenini döner.
func (s *Server) greet(ctx context.Context, conn *websocket.Conn, u *user) (note string) {
	ctx, cancel := context.WithTimeout(ctx, helloWait)
	defer cancel()
	_, data, err := conn.Read(ctx)
	var m Message
	if err != nil || json.Unmarshal(data, &m) != nil || m.Kind != Hello || m.Look == nil {
		return "Anlaşılamayan bağlantı"
	}
	if m.Version != Version {
		return "Oyun sürümleri farklı: iki tarafı da güncelleyin"
	}
	u.look = *m.Look
	u.look.Repair()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || len(s.users) >= s.maxUsers {
		return "Sunucu dolu"
	}
	s.users[u] = true
	u.send(Message{Kind: Rooms, Rooms: s.list()})
	return ""
}

func (u *user) write(ctx context.Context, conn *websocket.Conn) {
	defer u.gone()
	go func() { // uygulaması kapanan ya da ağı kopan oyuncu burada fark edilir
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(pingEvery):
			}
			wait, cancel := context.WithTimeout(ctx, pingWait)
			err := conn.Ping(wait)
			cancel()
			if err != nil {
				u.gone()
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-u.out:
			wait, cancel := context.WithTimeout(ctx, writeWait)
			err := conn.Write(wait, p.kind, p.data)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func (u *user) push(p packet) {
	select {
	case u.out <- p:
	default: // yetişemiyor: kopar, yoksa bellek dolar ve hep geçmişi görür
		u.gone()
	}
}

func (u *user) send(m Message) {
	data, err := json.Marshal(m)
	if err != nil {
		panic(err) // Message her zaman yazılabilir
	}
	u.push(packet{websocket.MessageText, data})
}

func (s *Server) remove(u *user) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leave(u)
	delete(s.users, u)
}

func (s *Server) handle(u *user, m Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch m.Kind {
	case Create:
		if u.room != nil {
			return
		}
		if len(s.rooms) >= s.maxRooms {
			u.send(Message{Kind: Refuse, Note: "Sunucuda boş oda yeri kalmadı"})
			return
		}
		s.next++
		m.Rules.Repair()
		r := &room{id: s.next, rules: m.Rules}
		s.rooms[r.id] = r
		s.enter(u, r, 0)
	case Join:
		r := s.rooms[m.Room]
		switch {
		case u.room != nil:
		case r == nil:
			u.send(Message{Kind: Refuse, Note: "Bu oda kapanmış"})
		case !r.info().Open():
			u.send(Message{Kind: Refuse, Note: "Bu oda dolu"})
		case r.users[0] == nil:
			s.enter(u, r, 0)
		default:
			s.enter(u, r, 1)
		}
	case Ready:
		if r := u.room; r != nil && r.match == nil {
			r.ready[u.slot] = true
			s.tell(r, "")
			if r.ready == [2]bool{true, true} {
				s.kickOff(r)
			}
		}
	case Leave:
		s.leave(u)
	}
}

func (r *room) info() RoomInfo {
	i := RoomInfo{ID: r.id, Rules: r.rules, Playing: r.match != nil}
	for _, u := range r.users {
		if u != nil {
			if i.Players++; i.Name == "" {
				i.Name = u.look.Name
			}
		}
	}
	return i
}

func (s *Server) list() []RoomInfo {
	list := make([]RoomInfo, 0, len(s.rooms))
	for _, r := range s.rooms {
		list = append(list, r.info())
	}
	slices.SortFunc(list, func(a, b RoomInfo) int { return a.ID - b.ID })
	return list
}

// publish odada olmayan herkese yeni listeyi yollar.
func (s *Server) publish() {
	m := Message{Kind: Rooms, Rooms: s.list()}
	for u := range s.users {
		if u.room == nil {
			u.send(m)
		}
	}
}

// tell odadakilere odanın durumunu yollar.
func (s *Server) tell(r *room, note string) {
	m := Message{Kind: Inside, Room: r.id, Ready: r.ready, Rules: r.rules, Note: note}
	for i, u := range r.users {
		if u != nil {
			m.Looks[i] = &u.look
		}
	}
	for i, u := range r.users {
		if u != nil {
			m.You = i
			u.send(m)
		}
	}
}

func (s *Server) enter(u *user, r *room, slot int) {
	u.room, u.slot, u.in = r, slot, sim.Input{}
	r.users[slot], r.ready = u, [2]bool{}
	s.tell(r, "")
	s.publish()
}

func (s *Server) leave(u *user) {
	r := u.room
	if r == nil {
		return
	}
	r.halt()
	u.room, r.users[u.slot], r.ready = nil, nil, [2]bool{}
	if r.users == [2]*user{} {
		delete(s.rooms, r.id)
	} else {
		s.tell(r, u.look.Name+" ayrıldı")
	}
	s.publish()
}

// halt süren maçı durdurur.
func (r *room) halt() {
	if r.match != nil {
		close(r.stop)
		r.match, r.stop = nil, nil
	}
}

func (s *Server) kickOff(r *room) {
	r.match, r.stop = sim.NewMatch(sim.Normal, 2, rand.Uint64()), make(chan struct{})
	r.match.SetRules(r.rules)
	r.match.Enter()
	for _, u := range r.users {
		u.in = sim.Input{}
		u.send(Message{Kind: Start, Rules: r.rules})
	}
	s.publish()
	go s.run(r, r.match, r.stop)
}

// run maçı gerçek zamanda oynatır ve her adımı iki oyuncuya yollar.
func (s *Server) run(r *room, m *sim.Match, stop chan struct{}) {
	tick := time.NewTicker(step)
	defer tick.Stop()
	for due := time.Now(); ; {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		now := time.Now()
		if now.Sub(due) > maxCatchUp*step {
			due = now.Add(-maxCatchUp * step)
		}
		for ; !due.After(now); due = due.Add(step) {
			if !s.advance(r, m) {
				return
			}
		}
	}
}

// advance maçı bir adım ilerletir; maç bittiyse false döner.
func (s *Server) advance(r *room, m *sim.Match) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.match != m {
		return false
	}
	var in [2]sim.Input
	for i, u := range r.users {
		in[i] = u.in
		u.in.Pass, u.in.Trick, u.in.Sub = false, false, false
	}
	m.Step(in)
	p := packet{websocket.MessageBinary, m.AppendState(nil)}
	for _, u := range r.users {
		u.push(p)
	}
	if m.Phase != sim.FullTime {
		return true
	}
	r.match, r.stop, r.ready = nil, nil, [2]bool{}
	s.tell(r, "")
	s.publish()
	return false
}

var (
	ErrAddr = errors.New("Adres anlaşılamadı")
	ErrGone = errors.New("Bağlantı koptu")
	ErrDial = errors.New("Sunucuya ulaşılamadı")
)
