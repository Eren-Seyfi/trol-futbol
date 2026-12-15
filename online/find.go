package online

import (
	"cmp"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Yerel ağdaki odalar UDP ile aranır: arayan "kim var" diye sorar, odası olan
// cevap verir. Soru hem yayınla (broadcast) hem de ağdaki her adrese ayrı ayrı
// gider, çünkü birçok telefon ve modem yayını iletmez.

const (
	findPort  = 7778
	findPorts = 3          // aynı bilgisayarda birkaç oyun açıksa sıradaki kapı
	question  = "FUTBOL? " // ardından sürüm gelir
	askEvery  = 2 * time.Second
	sweepOn   = 2 // kaç soruda bir bütün adresler yoklanır
	forgetAt  = 7 * time.Second
	replyMax  = 1200 // tek pakete sığsın
)

type reply struct {
	ID      uint64
	Version int
	Port    int
	Rooms   []RoomInfo
}

// answerFinders oda arayanlara cevap verir. Kapı açılamazsa oda yalnızca
// listede görünmez; adresle yine bağlanılır.
func (s *Server) answerFinders() {
	for i := range findPorts {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: findPort + i})
		if err != nil {
			continue
		}
		s.finder = conn
		go s.answer(conn)
		return
	}
}

func (s *Server) answer(conn *net.UDPConn) {
	buf := make([]byte, 64)
	for {
		n, from, err := conn.ReadFromUDPAddrPort(buf)
		if err != nil {
			s.mu.Lock()
			closed := s.closed
			s.mu.Unlock()
			if closed {
				return
			}
			time.Sleep(100 * time.Millisecond) // Windows ulaşılamayan adresi burada bildirir
			continue
		}
		// İnternetten gelen soruya cevap verilmez: sahte adresli sorularla
		// başkasına trafik yollatılmasın.
		if !near(from.Addr()) || string(buf[:n]) != question+strconv.Itoa(Version) {
			continue
		}
		s.mu.Lock()
		rooms := s.list()
		s.mu.Unlock()
		rooms = slices.DeleteFunc(rooms, func(r RoomInfo) bool { return !r.Open() })
		for {
			data, err := json.Marshal(reply{s.id, Version, s.port, rooms})
			if err == nil && len(data) > replyMax {
				rooms = rooms[:len(rooms)-1]
				continue
			}
			conn.WriteToUDPAddrPort(data, from)
			break
		}
	}
}

func near(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast()
}

// Found yerel ağda bulunan bir odadır.
type Found struct {
	RoomInfo
	Addr string
}

// Finder yerel ağı sürekli tarar.
type Finder struct {
	conn *net.UDPConn
	mu   sync.Mutex
	seen map[uint64]sighting
}

type sighting struct {
	reply
	addr string
	at   time.Time
}

// Find aramayı başlatır; bitince Close çağrılmalıdır.
func Find() (*Finder, error) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		return nil, err
	}
	f := &Finder{conn: conn, seen: map[uint64]sighting{}}
	go f.ask()
	go f.listen()
	return f, nil
}

func (f *Finder) Close() { f.conn.Close() }

func (f *Finder) ask() {
	msg := []byte(question + strconv.Itoa(Version))
	var broken bool
	send := func(a netip.Addr, port int) {
		_, err := f.conn.WriteToUDPAddrPort(msg, netip.AddrPortFrom(a, uint16(port)))
		broken = broken || isClosed(err)
	}
	for round := 0; !broken; round++ {
		own := addrs()
		for i := range findPorts {
			send(netip.AddrFrom4([4]byte{255, 255, 255, 255}), findPort+i)
			send(netip.AddrFrom4([4]byte{127, 0, 0, 1}), findPort+i)
			for _, a := range own {
				send(a, findPort+i)
			}
		}
		if round%sweepOn == 0 {
			for _, a := range own {
				for last := 1; last < 255 && !broken; last++ {
					b := a.As4()
					b[3] = byte(last)
					send(netip.AddrFrom4(b), findPort)
					if last%32 == 0 { // modemi boğma
						time.Sleep(5 * time.Millisecond)
					}
				}
			}
		}
		time.Sleep(askEvery)
	}
}

func isClosed(err error) bool { return errors.Is(err, net.ErrClosed) }

func (f *Finder) listen() {
	buf := make([]byte, 2048)
	for {
		n, from, err := f.conn.ReadFromUDPAddrPort(buf)
		if isClosed(err) {
			return
		}
		var r reply
		if err != nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if json.Unmarshal(buf[:n], &r) != nil || r.Version != Version || r.Port <= 0 || r.Port > 65535 {
			continue
		}
		f.saw(r, netip.AddrPortFrom(from.Addr().Unmap(), uint16(r.Port)).String(), time.Now())
	}
}

// saw bir cevabı kaydeder. Aynı sunucu birkaç adresten cevap verebilir: ilk
// görülen adres, cevap verdiği sürece değişmez. Yoksa oyuncu listeye basarken
// adres başka bir ağ kartınınkine dönebilirdi.
func (f *Finder) saw(r reply, addr string, now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	old, known := f.seen[r.ID]
	if known && old.addr != addr && now.Sub(old.at) <= forgetAt {
		old.reply = r
		f.seen[r.ID] = old
		return
	}
	f.seen[r.ID] = sighting{r, addr, now}
}

// Rooms şu an görünen odalardır, hep aynı sırada.
func (f *Finder) Rooms() []Found {
	f.mu.Lock()
	defer f.mu.Unlock()
	var list []Found
	for id, s := range f.seen {
		if time.Since(s.at) > forgetAt {
			delete(f.seen, id)
			continue
		}
		for _, r := range s.Rooms {
			r.Name = clip(r.Name)
			r.Rules.Repair()
			list = append(list, Found{r, s.addr})
		}
	}
	slices.SortFunc(list, func(a, b Found) int {
		return cmp.Or(cmp.Compare(a.Addr, b.Addr), cmp.Compare(a.ID, b.ID))
	})
	return list
}

func clip(s string) string {
	if r := []rune(s); len(r) > 24 {
		return string(r[:24])
	}
	return s
}

var extraAddrs atomic.Value // string

// SetAddrs cihazın adreslerini dışarıdan verir (virgülle ayrılmış). Android 11
// ve sonrası Go'nun ağ kartlarını listelemesine izin vermez.
func SetAddrs(list string) { extraAddrs.Store(list) }

// addrs bu cihazın yerel ağdaki IPv4 adresleridir.
func addrs() []netip.Addr {
	var list []netip.Addr
	add := func(a netip.Addr) {
		if a = a.Unmap(); a.Is4() && !a.IsLoopback() && near(a) && !slices.Contains(list, a) {
			list = append(list, a)
		}
	}
	// İnternete giden yolun adresi: UDP'de Dial paket göndermez.
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		add(c.LocalAddr().(*net.UDPAddr).AddrPort().Addr())
		c.Close()
	}
	if s, ok := extraAddrs.Load().(string); ok {
		for part := range strings.SplitSeq(s, ",") {
			if a, err := netip.ParseAddr(part); err == nil {
				add(a)
			}
		}
	}
	if found, err := net.InterfaceAddrs(); err == nil {
		for _, a := range found {
			if n, ok := a.(*net.IPNet); ok {
				if ip, ok := netip.AddrFromSlice(n.IP); ok {
					add(ip)
				}
			}
		}
	}
	// Ev ve telefon ağları çoğunlukla 192.168'dir; 10 ve 172 sık sık VPN ya da
	// sanal ağdır.
	slices.SortStableFunc(list, func(a, b netip.Addr) int { return cmp.Compare(b.As4()[0], a.As4()[0]) })
	return list
}

// LocalAddrs arkadaşına söyleyebileceğin adreslerdir.
func LocalAddrs() (list []string) {
	for _, a := range addrs() {
		list = append(list, a.String())
	}
	return list
}
