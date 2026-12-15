package game

import (
	"encoding/json"
	"errors"
	"image/color"
	"io/fs"
	"log"
	"math/rand/v2"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/sim"
	"futbol/team"
)

// side maçtaki bir takımın görünen yüzüdür.
type side struct {
	name       string
	kit        team.Kit
	logo, flag *ebiten.Image
	cards      [sim.SquadSize]team.Card // ilk beş ve yedekler; altyapının ve kurmaca rakiplerin adı yoktur
	gear       [team.ItemCount]bool     // tribündeki eşyalar
	fill       float64                  // tribünün doluluğu, 0..1
}

func (s *side) main() color.NRGBA { return paletteColor(s.kit.Main) }
func (s *side) trim() color.NRGBA { return paletteColor(s.kit.Trim) }

// contrast iki renk arasındaki uzaklıktır, 0..765.
func contrast(a, b color.NRGBA) int {
	d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}

// pickRival forması seninkine karışmayan takımlardan birini rastgele seçer.
func pickRival(own team.Kit) *team.Rival {
	var far []*team.Rival
	for _, r := range team.Rivals {
		if contrast(paletteColor(own.Main), paletteColor(r.Kit.Main)) >= 240 {
			far = append(far, r)
		}
	}
	return far[rand.IntN(len(far))] // test her renge karşı rakip olduğunu denetler
}

// rivalGear rakip taraftarların getirdikleridir.
var rivalGear = []team.Item{team.Scarf, team.Flags, team.Cap, team.Drum, team.Snare}

func worn(list []team.Item) (gear [team.ItemCount]bool) {
	for _, i := range list {
		gear[i] = true
	}
	return gear
}

func fullness(fans int) float64 { return min(0.95, 0.3+float64(fans)/450) }

// dress maça çıkacak iki takımı hazırlar.
func (g *Game) dress() {
	g.sides[sim.Home] = side{name: g.club.Name, kit: g.club.Kit, logo: g.logo, flag: g.flag, gear: worn(g.club.Worn), fill: fullness(g.club.Fans)}
	g.sides[sim.Home].cards = g.club.Cards()
	r, chosen := team.FindRival(g.rivalName())
	if !chosen {
		r = pickRival(g.club.Kit)
	}
	g.rival = r
	g.sides[sim.Away] = side{name: r.Name, kit: awayKit(g.club.Kit, r.Kit), gear: worn(rivalGear), fill: 0.45,
		logo: artImage(r.Logo), flag: artImage(r.Flag)}
	copy(g.sides[sim.Away].cards[:], r.Cards[:]) // gerisi altyapıdan, adsız
}

// clubChanged takım her değiştiğinde çağrılır: resimleri yeniler, kaydeder.
func (g *Game) clubChanged() {
	g.logo, g.flag = artImage(g.club.Logo), artImage(g.club.Flag)
	s := &g.sides[sim.Home]
	s.name, s.kit, s.logo, s.flag = g.club.Name, g.club.Kit, g.logo, g.flag
	s.gear, s.fill = worn(g.club.Worn), fullness(g.club.Fans)
	if g.file == "" {
		return
	}
	if err := saveJSON(g.clubPath(), g.club); err != nil {
		log.Printf("takım kaydedilemedi: %v", err)
	}
}

// clubPath takımın dosyasıdır. Test modunun takımı ayrı durur ki gerçek takım
// bozulmasın.
func (g *Game) clubPath() string {
	name := "takim.json"
	if g.club.Test {
		name = "takim-test.json"
	}
	return filepath.Join(filepath.Dir(g.file), name)
}

// openClubFile ayarlardaki moda göre gerçek takımı ya da test takımını açar.
func (g *Game) openClubFile() {
	g.club = &team.Club{Test: g.set.Test == 1}
	if g.file == "" {
		g.club = team.New()
	} else {
		g.club = loadClub(g.clubPath())
	}
	if g.set.Test == 1 {
		g.club.Unlock()
	}
	g.logo, g.flag = artImage(g.club.Logo), artImage(g.club.Flag)
	g.dress()
}

// loadClub kayıtlı takımı okur; yoksa ya da bozuksa yeni takım verir.
func loadClub(path string) *team.Club {
	data, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return team.New()
	}
	c := &team.Club{}
	if err == nil {
		err = json.Unmarshal(data, c)
	}
	if err != nil {
		log.Printf("takım okunamadı, yeni takım kuruluyor: %v", err)
		// Bozuk dosyanın üstüne yazılmasın; belki elle kurtarılır.
		if err := setAside(path); err != nil {
			log.Print(err)
		}
		return team.New()
	}
	c.Repair()
	return c
}

func saveJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		return err
	}
	return writeFile(path, data)
}
