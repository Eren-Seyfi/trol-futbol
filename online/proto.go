// Package online iki cihazın aynı maçı oynamasını sağlar.
//
// Maçı Server oynatır; bir oyuncunun cihazında (yerel ağ) ya da ayrı bir
// bilgisayarda (cmd/sunucu) çalışabilir. Odayı kuran dahil bütün oyuncular
// Client ile bağlanır: tuşlarını gönderir, her adımın sonucunu alır.
// Metin mesajları JSON'dur (Message); ikili mesajlar istemciden girdi,
// sunucudan maç görüntüsüdür (sim.Match.AppendState).
package online

import (
	"encoding/binary"
	"math"
	"net"
	"net/url"
	"strconv"
	"strings"

	"futbol/sim"
	"futbol/team"
)

const (
	// Version iki taraf anlaşamayacak kadar değişince artırılır.
	Version = 8
	// Port sunucunun varsayılan TCP kapısıdır.
	Port = 7777

	path      = "/futbol"
	maxClient = 16 << 10 // istemciden gelebilecek en uzun mesaj
	maxServer = 64 << 10
)

// Message türleri. Parantez içi kimin gönderdiğidir.
const (
	Hello  = "merhaba" // (istemci) ilk mesaj: Version, Look
	Create = "kur"     // (istemci) oda kur: Rules
	Join   = "katıl"   // (istemci) Room numaralı odaya gir
	Ready  = "hazır"   // (istemci) maça hazır; iki oyuncu da hazırsa maç başlar
	Leave  = "ayrıl"   // (istemci) odadan çık
	Rooms  = "odalar"  // (sunucu) oda listesi; değiştikçe gelir
	Inside = "oda"     // (sunucu) bulunduğun odanın durumu
	Start  = "başla"   // (sunucu) maç başladı
	Refuse = "olmaz"   // (sunucu) istek yapılamadı: Note
)

// Message bir metin mesajıdır; hangi alanların dolu olduğu Kind'a bağlıdır.
type Message struct {
	Kind    string
	Version int           `json:",omitempty"`
	Look    *team.Look    `json:",omitempty"`
	Looks   [2]*team.Look `json:",omitzero"` // boş yer nil
	Ready   [2]bool       `json:",omitzero"`
	You     int           `json:",omitempty"` // odadaki yerin: 0 soldaki, 1 sağdaki takım
	Room    int           `json:",omitempty"`
	Rooms   []RoomInfo    `json:",omitempty"`
	Rules   sim.Rules     `json:",omitzero"`
	Note    string        `json:",omitempty"`
}

// RoomInfo listedeki bir odadır.
type RoomInfo struct {
	ID      int
	Name    string
	Players int
	Playing bool
	Rules   sim.Rules
}

// Open odaya girilebileceğini söyler.
func (r RoomInfo) Open() bool { return r.Players < 2 && !r.Playing }

// Girdi 9 bayttır: yönün iki bileşeni ve basılı düğmeler.
const inputSize = 9

func appendInput(b []byte, in sim.Input) []byte {
	b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(in.Move.X)))
	b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(in.Move.Y)))
	var keys byte
	for i, on := range []bool{in.Sprint, in.Shoot, in.Pass, in.Trick, in.Sub} {
		if on {
			keys |= 1 << i
		}
	}
	return append(b, keys)
}

func readInput(b []byte) (in sim.Input, ok bool) {
	if len(b) != inputSize {
		return in, false
	}
	x := float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	y := float64(math.Float32frombits(binary.LittleEndian.Uint32(b[4:])))
	if !(math.Abs(x) <= 2 && math.Abs(y) <= 2) { // NaN de burada elenir
		return in, false
	}
	return sim.Input{Move: sim.Vec{X: x, Y: y}.Limit(1), Sprint: b[8]&1 > 0, Shoot: b[8]&2 > 0, Pass: b[8]&4 > 0, Trick: b[8]&8 > 0, Sub: b[8]&16 > 0}, true
}

// URL oyuncunun yazdığı adresi bağlantı adresine çevirir: "192.168.1.5",
// "oyun.ornek.com:9000" ya da "https://ornek.com".
func URL(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	scheme, rest, found := strings.Cut(addr, "://")
	if !found {
		scheme, rest = "ws", addr
	}
	switch scheme {
	case "http":
		scheme = "ws"
	case "https":
		scheme = "wss"
	}
	rest, _, _ = strings.Cut(rest, "/")
	if net.ParseIP(rest) != nil && strings.Contains(rest, ":") {
		rest = "[" + rest + "]" // çıplak IPv6
	}
	u, err := url.Parse(scheme + "://" + rest + path)
	if err != nil || u.Hostname() == "" || scheme != "ws" && scheme != "wss" {
		return "", ErrAddr
	}
	if u.Port() == "" && !found { // şema yazılmadıysa oyunun kendi kapısı
		u.Host = net.JoinHostPort(u.Hostname(), strconv.Itoa(Port))
	}
	return u.String(), nil
}
