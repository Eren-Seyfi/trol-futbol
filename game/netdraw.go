package game

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/online"
)

func (n *netView) drawNote(c canvas, x, y float64, align text.Align) {
	clr := gold
	if n.bad {
		clr = colorBad
	}
	c.fit(n.note, x, y, 19, 800, align, clr)
}

func (g *Game) drawOnline(c canvas) {
	n := &g.net
	c.dim()
	c.text("ONLINE", 40, 44, 42, text.AlignStart, white)
	list := g.onlineButtons()
	for i, b := range list[:netRows] {
		switch {
		case i <= netServer:
			g.drawTab(c, b, 24, (i == netServer) == n.server, i == n.focus)
		case (i == netPrev || i == netNext) && len(n.entries()) <= netPerPage: // tek sayfa
		default:
			b.draw(c, 24, g.lit(i, n.focus))
		}
	}
	rooms := n.visible()
	for i, r := range rooms {
		b := list[netRows+i]
		back, main, sub := panelBack, white, muted
		if g.lit(netRows+i, n.focus) {
			back, main, sub = gold, ink, ink
		}
		c.rect(b.x, b.y, b.w, b.h, back)
		c.icon(iconDuo, b.x+44, b.y+b.h/2, 34, sub)
		c.fit(r.Name, b.x+88, b.y+30, 25, 480, text.AlignStart, main)
		note := rulesText(r.Rules)
		if r.addr != "" {
			note += "   " + r.addr
		}
		c.text(note, b.x+88, b.y+62, 16, text.AlignStart, sub)
		state := "Katıl"
		if r.Playing {
			state = "Maç sürüyor"
		} else if !r.Open() {
			state = "Dolu"
		}
		c.text(state, b.x+b.w-24, b.y+b.h/2, 22, text.AlignEnd, main)
	}
	if len(rooms) == 0 {
		c.rect(40, 180, 810, 282, panelBack)
		title, help := "Oda aranıyor...", "Arkadaşın aynı Wi-Fi ağında \"Oda kur\" deyince burada görünür.\nGörünmezse \"Adresle bağlan\" ile onun ekranındaki adresi yaz."
		switch {
		case inBrowser && !n.server:
			title, help = "Yerel ağ tarayıcıda yok", "Sunucu sekmesinden oyna ya da oyunu bilgisayara, telefona kur."
		case n.server && n.client != nil:
			title, help = "Henüz oda yok", "\"Oda kur\" ile ilk odayı sen aç."
		case n.server && n.dialing != nil:
			title, help = "Bağlanıyor...", g.serverAddr()
		case n.server && g.serverAddr() == "":
			title, help = "Sunucu seçilmedi", "\"Sunucu adresi\" ile adresini yaz.\nKendi sunucunu açmak için: make run sunucu"
		case n.server:
			title, help = "Bağlı değil", "Yeniden denemek için Sunucu sekmesine bas."
		}
		c.text(title, 445, 270, 32, text.AlignCenter, pulse(g.ticks, white))
		c.text(help, 445, 350, 18, text.AlignCenter, muted)
	}
	if n.server && n.client != nil {
		c.fit("Bağlı: "+strings.TrimPrefix(n.client.Addr, "http://"), 1240, 44, 20, 560, text.AlignEnd, muted)
	}
	n.drawNote(c, 40, 690, text.AlignStart)
}

func (g *Game) drawAddress(c canvas) {
	n := &g.net
	c.dim()
	c.text("SUNUCU ADRESİ", 40, 44, 42, text.AlignStart, white)
	c.rect(designW/2-500, 100, 1000, 80, panelBack)
	s := string(n.address)
	if s == "" {
		c.text("örnek: 192.168.1.5", designW/2, 140, 32, text.AlignCenter, touchEdge)
	} else {
		c.fit(s, designW/2, 140, 38, 960, text.AlignCenter, white)
		if g.ticks/30%2 == 0 {
			c.rect(designW/2+min(960, textWidth(s, 38))/2+5, 118, 4, 44, gold)
		}
	}
	c.text(fmt.Sprintf("Oda kuran arkadaşının ekranındaki adres ya da sunucunun adı. Kapı yazmazsan %d kullanılır.", online.Port),
		designW/2, 212, 17, text.AlignCenter, muted)
	for i, b := range addressButtons() {
		b.draw(c, 26, g.lit(i, n.focus))
	}
}

func (g *Game) drawRoom(c canvas) {
	n := &g.net
	c.dim()
	c.text("ODA", 40, 44, 42, text.AlignStart, white)
	c.text(rulesText(n.room.Rules), 1240, 44, 24, text.AlignEnd, muted)
	for i, l := range n.room.Looks {
		x := []float64{100, 720}[i]
		c.rect(x, 100, 460, 360, panelBack)
		if l == nil {
			c.icon(iconDuo, x+230, 240, 80, pulse(g.ticks, muted))
			c.text("Rakip bekleniyor...", x+230, 330, 26, text.AlignCenter, pulse(g.ticks, white))
			continue
		}
		s := &g.sides[i]
		c.rect(x, 100, 460, 8, s.main())
		c.image(s.logo, x+30, 130, 168, 168)
		c.image(s.flag, x+228, 150, 198, 132)
		c.frame(x+228, 150, 198, 132, 2, touchEdge)
		c.fit(s.name, x+230, 338, 38, 420, text.AlignCenter, white)
		who := "Rakip"
		if i == n.room.You {
			who = "Sen"
		}
		c.text(who, x+230, 376, 18, text.AlignCenter, muted)
		if n.room.Ready[i] {
			c.icon(iconDone, x+172, 424, 28, gold)
			c.text("HAZIR", x+196, 425, 26, text.AlignStart, gold)
		} else {
			c.text("Hazır değil", x+230, 425, 20, text.AlignCenter, muted)
		}
	}
	c.text("VS", designW/2, 280, 60, text.AlignCenter, gold)
	if n.host != nil && !n.full() {
		if list := online.LocalAddrs(); len(list) > 0 {
			if len(list) > 3 {
				list = list[:3]
			}
			addr := strings.Join(list, "  ya da  ")
			if p := n.host.Port(); p != online.Port {
				addr = strings.ReplaceAll(addr, "  ya da  ", fmt.Sprintf(":%d  ya da  ", p)) + fmt.Sprintf(":%d", p)
			}
			c.text("Arkadaşın odayı listede göremezse şu adresi yazsın:", designW/2, 494, 18, text.AlignCenter, muted)
			c.fit(addr, designW/2, 526, 28, 1100, text.AlignCenter, white)
		}
	} else if n.full() && n.note == "" {
		c.text("İkiniz de hazır olunca maç başlar. Online maçta takımların gücü eşittir.", designW/2, 510, 19, text.AlignCenter, muted)
	}
	n.drawNote(c, designW/2, 562, text.AlignCenter)
	for i, b := range roomButtons(g.ui()) {
		if i == roomReady && (!n.full() || n.room.Ready[n.room.You]) {
			c.rect(b.x, b.y, b.w, b.h, touchBack)
			b.label = "Bekleniyor"
			if n.full() {
				b.label = "Hazırsın"
			}
			c.text(b.label, b.x+b.w/2, b.y+b.h/2, g.ui().size(22, 27), text.AlignCenter, muted)
			continue
		}
		b.draw(c, g.ui().size(22, 27), g.lit(i, n.focus))
	}
}
