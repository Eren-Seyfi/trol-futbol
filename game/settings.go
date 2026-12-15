package game

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"path/filepath"
	"slices"
	"strconv"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// settings oyuncunun seçimleridir. Her alan, aşağıdaki tabloda ilgili
// satırın values listesindeki sıradır.
type settings struct {
	Master, Crowd, Effects int
	Speed, Switch          int
	Scale, Alpha, Side     int
	Menu                   int                   // menü düğmelerinin boyutu
	Test                   int                   // test modu açık mı
	Level                  int                   // rakibin zorluğu (sim.Difficulty)
	Rival                  string                // seçilen rakibin adı; boşsa her maçta rastgele
	Rules                  sim.Rules             // son seçilen maç ayarları
	Saved                  [savedRules]sim.Rules // oyuncunun kaydettikleri; boş yerler sonda
	Banned                 uint64                // trol modunda kapatılan eşya ve olaylar; mod kapalıyken de saklanır
	Wait                   int                   // trol modunda iki olay arasındaki süre; Banned gibi saklanır
	Server                 string                // son kullanılan online sunucu adresi
	Spots                  spots                 // dokunmatik kontrollerin yerleri
}

var defaults = settings{Master: 10, Crowd: 10, Effects: 10, Speed: 1, Level: int(sim.Normal), Rules: sim.DefaultRules, Scale: 10, Alpha: 1, Menu: (100 - menuScaleMin) / menuScaleStep}

// Seçeneklerin oyundaki karşılıkları.
var (
	speedPercent = []int{80, 100, 125}
	touchAlphas  = []float64{0.5, 1, 1.7}
)

// setting ayar ekranındaki bir satırdır.
type setting struct {
	icon       icon
	name, note string
	values     []string
	at         func(*settings) *int
}

type settingsTab struct {
	icon icon
	name string
	rows []setting
}

const touchTab, menuTab, testTab = 2, 3, 4

var settingsTabs = []settingsTab{
	{iconSpeaker, "Ses", []setting{
		{iconSpeaker, "Ana ses", "Bütün sesler", percents, func(s *settings) *int { return &s.Master }},
		{iconCrowd, "Tribün", "Gol sevinci, tezahürat ve uğultu", percents, func(s *settings) *int { return &s.Crowd }},
		{iconBell, "Efektler", "Vuruş, düdük ve menü sesleri", percents, func(s *settings) *int { return &s.Effects }},
	}},
	{iconPad, "Oynanış", []setting{
		{iconSpeed, "Oyun hızı", "Yavaş: düşünmek için daha çok zaman", []string{"Yavaş", "Normal", "Hızlı"}, func(s *settings) *int { return &s.Speed }},
		{iconSwap, "Oyuncu değişimi", "Otomatik: top kimdeyse ona en yakın oyuncuna geçer", []string{"Otomatik", "Elle"}, func(s *settings) *int { return &s.Switch }},
	}},
	{iconPhone, "Dokunmatik", []setting{
		{iconSize, "Düğme boyutu", "Basılı tutunca hızlı değişir", scales, func(s *settings) *int { return &s.Scale }},
		{iconEye, "Belirginlik", "Düğmelerin sahayı ne kadar örttüğü", []string{"Soluk", "Normal", "Belirgin"}, func(s *settings) *int { return &s.Alpha }},
		{iconStick, "Hareket çubuğu", "Düğmeler öbür tarafa geçer", []string{"Solda", "Sağda"}, func(s *settings) *int { return &s.Side }},
	}},
	{iconGrid, "Menü", []setting{
		{iconSize, "Düğme boyutu", "Ana menü, duraklatma ve maç sonu düğmeleri", menuScales, func(s *settings) *int { return &s.Menu }},
	}},
	{iconCrown, "Test", []setting{
		{iconCrown, "Test modu", "Sınırsız para ve enerji, bütün oyuncular ve eşyalar", []string{"Kapalı", "Açık"}, func(s *settings) *int { return &s.Test }},
	}},
}

var percents = func() []string {
	list := []string{"Kapalı"}
	for i := 1; i <= 10; i++ {
		list = append(list, "%"+strconv.Itoa(i*10))
	}
	return list
}()

// Düğme boyutu: yüzde 50'den 150'ye, beşer beşer.
const scaleMin, scaleStep = 50, 5

var scales = func() (list []string) {
	for p := scaleMin; p <= 150; p += scaleStep {
		list = append(list, "%"+strconv.Itoa(p))
	}
	return list
}()

// Menü düğmeleri: yüzde 60'tan 130'a, onar onar.
const menuScaleMin, menuScaleStep = 60, 10

var menuScales = func() (list []string) {
	for p := menuScaleMin; p <= 130; p += menuScaleStep {
		list = append(list, "%"+strconv.Itoa(p))
	}
	return list
}()

// flip yerleşimi öbür ele çevirir.
func (s *settings) flip() {
	for i, p := range s.Spots {
		if p != (spot{}) {
			s.Spots[i].X = 1 - p.X
		}
	}
}

// change satırı by kadar ilerletir; sınırda durur. Değiştiyse true döner.
func (r setting) change(s *settings, by int) bool {
	v := r.at(s)
	old := *v
	*v = min(len(r.values)-1, max(0, old+by))
	return *v != old
}

// repair elle bozulmuş ya da eski sürümden kalmış değerleri düzeltir.
func (s *settings) repair() {
	for _, tab := range settingsTabs {
		for _, r := range tab.rows {
			if v := r.at(s); *v < 0 || *v >= len(r.values) {
				*v = *r.at(&defaults)
			}
		}
	}
	if s.Level < 0 || s.Level >= len(levelName) {
		s.Level = defaults.Level
	}
	if _, ok := team.FindRival(s.Rival); !ok {
		s.Rival = ""
	}
	s.Rules.Repair()
	s.Banned &= sim.AllPicks
	saved := s.Saved
	s.Saved = [savedRules]sim.Rules{}
	n := 0
	for _, r := range saved {
		if r == (sim.Rules{}) {
			continue
		}
		if r.Repair(); r != sim.DefaultRules && !slices.Contains(s.Saved[:n], r) {
			s.Saved[n] = r
			n++
		}
	}
}

// spots kontrollerin yerleridir.
type spots [controlCount]spot

// UnmarshalJSON hile düğmesinden önceki beşli listeyi de okur: çubuk sondadır,
// yeni düğme onun önüne girer.
func (s *spots) UnmarshalJSON(data []byte) error {
	var list []spot
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	if len(list) == controlCount-1 {
		list = slices.Insert(list, touchTrick, spot{})
	}
	*s = spots{}
	copy(s[:], list)
	return nil
}

var configDir atomic.Value // string

// SetDir ayarların kaydedileceği klasörü seçer. Yalnızca Android'de gerekir;
// oyun başlamadan çağrılmalıdır.
func SetDir(dir string) { configDir.Store(dir) }

func settingsPath() (string, error) {
	if dir, ok := configDir.Load().(string); ok {
		return filepath.Join(dir, "ayarlar.json"), nil
	}
	return defaultPath()
}

// loadSettings dosya yoksa ya da okunamıyorsa varsayılanları verir.
func loadSettings(path string) settings {
	s := defaults
	data, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s
	}
	if err == nil {
		err = json.Unmarshal(data, &s)
	}
	if err != nil {
		log.Printf("ayarlar okunamadı, varsayılanlar kullanılıyor: %v", err)
		return defaults
	}
	s.repair()
	return s
}

// openSettingsFile kayıtlı ayarları ilk karede yükler.
func (g *Game) openSettingsFile() {
	path, err := settingsPath()
	if err != nil {
		log.Printf("ayarlar kaydedilmeyecek: %v", err)
		return
	}
	g.file, g.set = path, loadSettings(path)
	if testMode.Load() && g.set.Test == 0 {
		g.set.Test = 1
		g.saveSettings()
	}
	g.applySettings()
	g.openClubFile()
}

var testMode atomic.Bool

// TestMode oyunu test modunda açtırır; oyun başlamadan çağrılmalıdır. Mod
// ayarlardan kapatılana dek açık kalır.
func TestMode() { testMode.Store(true) }

func (g *Game) applySettings() {
	g.touch.size = float64(scaleMin+scaleStep*g.set.Scale) / 100
	g.touch.mirror, g.touch.spots = g.set.Side == 1, g.set.Spots
	if g.humans > 0 { // duraklatılmış maçta da hemen geçerli olsun
		g.match.ManualSwitch = g.set.Switch == 1
	}
	if g.sound != nil {
		g.sound.crowdGain = float64(g.set.Master*g.set.Crowd) / 100
		g.sound.effectGain = float64(g.set.Master*g.set.Effects) / 100
	}
}

func (g *Game) settingsChanged() {
	g.applySettings()
	if g.club.Test != (g.set.Test == 1) {
		g.openClubFile()
	}
	g.sound.blipMove()
	g.saveSettings()
}

func (g *Game) saveSettings() {
	if g.file == "" {
		return
	}
	if err := saveJSON(g.file, g.set); err != nil {
		log.Printf("ayarlar kaydedilemedi: %v", err)
	}
}

// settingsView ayar ekranının durumudur.
type settingsView struct {
	tab, row int
	paused   bool // duraklatılmış maçtan açıldı; kapanınca oraya dönülür
	repeat   repeater
}

func (g *Game) openSettings() {
	g.setView = settingsView{paused: g.screen == matchScreen}
	g.screen = settingsScreen
}

func (g *Game) closeSettings() {
	if g.setView.paused {
		g.screen = matchScreen
	} else {
		g.openMenu()
	}
}

// Ayar ekranının yerleşimi.
const (
	setX, setW    = 240.0, 800.0
	setTop, setH  = 206.0, 84.0
	setStep       = 98.0
	setKey        = 68.0
	setMinus      = setX + setW - 340
	setPlus       = setX + setW - 12 - setKey
	setValue      = (setMinus + setPlus + setKey) / 2
	settingsCount = 3 // bir sekmedeki en çok satır
)

// Düğme listesi: önce sekmeler, sonra her satırın - ve + düğmesi, sonra
// geri ve sıfırla.
const (
	setRows  = 5
	setBack  = setRows + 2*settingsCount
	setReset = setBack + 1
	setPlace = setReset + 1 // yalnızca dokunmatik sekmesinde
)

func settingsButtons(tab int) []button {
	var list []button
	for i, tab := range settingsTabs {
		list = append(list, button{setX + float64(i)*162, 118, 152, 68, tab.icon, tab.name})
	}
	for i := range settingsCount {
		if i >= len(settingsTabs[tab].rows) { // sıra numaraları değişmesin diye boş durur
			list = append(list, button{}, button{})
			continue
		}
		y := setTop + float64(i)*setStep + (setH-setKey)/2
		list = append(list, button{setMinus, y, setKey, setKey, iconMinus, ""}, button{setPlus, y, setKey, setKey, iconPlus, ""})
	}
	list = append(list,
		button{designW/2 - 250, 506, 240, 56, iconBack, "Geri (Esc)"},
		button{designW/2 + 10, 506, 240, 56, iconAgain, "Varsayılana dön"})
	if tab == touchTab {
		list = append(list, button{designW/2 - 250, 574, 500, 56, iconMove, "Düğmeleri yerleştir"})
	}
	return list
}

func (g *Game) updateSettings() {
	v := &g.setView
	rows := settingsTabs[v.tab].rows
	tab, by := v.tab, 0
	hit, again := v.repeat.hit(g.mouse, settingsButtons(v.tab))
	if again && (hit < setRows || hit >= setBack) {
		return // yalnızca - ve + tekrarlanır
	}
	side := g.set.Side
	switch {
	case hit >= 0 && hit < setRows:
		tab = hit
	case hit >= setRows && hit < setBack:
		v.row = (hit - setRows) / 2
		by = (hit-setRows)%2*2 - 1
	case hit == setReset:
		fresh := defaults
		// Bunlar bu ekranın ayarları değil.
		fresh.Server, fresh.Test, fresh.Rules, fresh.Saved, fresh.Banned, fresh.Wait = g.set.Server, g.set.Test, g.set.Rules, g.set.Saved, g.set.Banned, g.set.Wait
		fresh.Level, fresh.Rival = g.set.Level, g.set.Rival
		if g.set != fresh {
			g.set = fresh
			g.settingsChanged()
		}
	case hit == setBack || g.escape || pressed(ebiten.KeyM) || g.pads.pressed(padBack, padShoot):
		g.closeSettings()
		return
	case hit == setPlace:
		g.openLayout()
		return
	case pressed(ebiten.KeyTab) || g.pads.pressed(ebiten.StandardGamepadButtonFrontTopRight):
		tab = (tab + 1) % len(settingsTabs)
	case g.pads.pressed(ebiten.StandardGamepadButtonFrontTopLeft):
		tab = (tab + len(settingsTabs) - 1) % len(settingsTabs)
	case pressed(ebiten.KeyArrowUp, ebiten.KeyW) || g.pads.move < 0:
		v.row = (v.row + len(rows) - 1) % len(rows)
	case pressed(ebiten.KeyArrowDown, ebiten.KeyS) || g.pads.move > 0:
		v.row = (v.row + 1) % len(rows)
	case pressed(ebiten.KeyArrowLeft, ebiten.KeyA) || g.pads.side < 0:
		by = -1
	case pressed(ebiten.KeyArrowRight, ebiten.KeyD) || g.pads.side > 0:
		by = 1
	}
	if tab != v.tab {
		v.tab, v.row = tab, 0
		g.sound.blipMove()
	}
	if v.paused && v.tab == testTab { // takım maçın ortasında değişmesin
		by = 0
	}
	if by != 0 && rows[v.row].change(&g.set, by) {
		if g.set.Side != side {
			g.set.flip()
		}
		g.settingsChanged()
	}
}

func (g *Game) drawSettings(c canvas) {
	const cx = designW / 2
	v := g.setView
	c.dim()
	c.text("AYARLAR", cx, 66, 54, text.AlignCenter, white)
	if v.tab == touchTab { // değişiklik anında görülsün
		g.drawControls(c, previewSigns)
	}
	if v.tab == menuTab {
		c.text("Örnek", cx, setTop+setStep+22, 16, text.AlignCenter, muted)
		b := menuButtons(g.ui())[0]
		b.x, b.y, b.icon = cx-b.w/2, setTop+setStep+40, iconPlay
		b.draw(c, g.ui().size(21, 32), false)
	}
	if v.tab == testTab {
		c.text("Test modunun kendi takımı vardır: gerçek takımın, paran ve kadroların değişmez.", cx, setTop+setStep+30, 18, text.AlignCenter, white)
	}
	list := settingsButtons(v.tab)
	over := g.mouse.over(list)
	for i, b := range list[:setRows] {
		b.draw(c, 22, i == v.tab)
	}
	for i, r := range settingsTabs[v.tab].rows {
		y := setTop + float64(i)*setStep
		c.rect(setX, y, setW, setH, panelBack)
		if i == v.row && !g.touch.active {
			c.rect(setX, y, 6, setH, gold)
		}
		c.icon(r.icon, setX+44, y+setH/2, 34, gold)
		c.text(r.name, setX+80, y+30, 24, text.AlignStart, white)
		if v.paused && v.tab == testTab {
			r.note = "Maçtayken değiştirilemez: ana menüden aç ya da kapat"
		}
		c.text(r.note, setX+80, y+60, 14, text.AlignStart, muted)
		at := *r.at(&g.set)
		c.text(r.values[at], setValue, y+setH/2, 24, text.AlignCenter, gold)
		for k, dead := range []bool{at == 0, at == len(r.values)-1} {
			n := setRows + 2*i + k
			if b := list[n]; dead {
				c.rect(b.x, b.y, b.w, b.h, touchBack)
			} else {
				b.draw(c, 34, n == over)
			}
		}
	}
	for i := setBack; i < len(list); i++ {
		list[i].label = g.plain(list[i].label)
		list[i].draw(c, 20, i == over)
	}
	switch {
	case v.tab == 0 && g.sound == nil:
		c.text("Ses aygıtı yok ya da oyun -sessiz ile açıldı", cx, 596, 16, text.AlignCenter, gold)
	case v.tab == 0 && g.sound.muted:
		c.text("Ses kapalı: açmak için N", cx, 596, 16, text.AlignCenter, gold)
	}
	if !g.touch.active {
		c.text("Yukarı / Aşağı: seç   Sol / Sağ: değiştir   Tab: sekme   Esc: geri", cx, 660, 16, text.AlignCenter, white)
	}
}
