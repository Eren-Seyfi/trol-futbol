package game

import (
	"embed"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/sim"
)

// icon bir Lucide ikonunun SVG metnidir. Boş değer ikon yok demektir.
type icon string

// ikon klasöründekiler Lucide setinden kopyalanmıştır (LISANS-lucide.txt).
// Beyaz çizilirler ki ekranda istenen renge boyanabilsinler.
//
//go:embed ikon/*.svg
var iconFiles embed.FS

// loadIcon dosya adı yanlışsa oyun açılırken durur; test bunu yakalar.
func loadIcon(name string) icon {
	svg, err := iconFiles.ReadFile("ikon/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	return icon(svg)
}

var (
	iconEasy    = loadIcon("smile")
	iconMedium  = loadIcon("meh")
	iconHard    = loadIcon("angry")
	iconDuo     = loadIcon("users")
	iconSounds  = loadIcon("music")
	iconGear    = loadIcon("settings")
	iconPlay    = loadIcon("play")
	iconPause   = loadIcon("pause")
	iconStop    = loadIcon("square")
	iconAgain   = loadIcon("rotate-ccw")
	iconHome    = loadIcon("house")
	iconBack    = loadIcon("arrow-left")
	iconDone    = loadIcon("check")
	iconMinus   = loadIcon("minus")
	iconPlus    = loadIcon("plus")
	iconMove    = loadIcon("move")
	iconSpeaker = loadIcon("volume-2")
	iconCrowd   = loadIcon("megaphone")
	iconBell    = loadIcon("bell")
	iconPad     = loadIcon("gamepad-2")
	iconPhone   = loadIcon("smartphone")
	iconTimer   = loadIcon("timer")
	iconSpeed   = loadIcon("gauge")
	iconSwap    = loadIcon("arrow-left-right")
	iconSize    = loadIcon("maximize-2")
	iconEye     = loadIcon("eye")
	iconStick   = loadIcon("joystick")
	iconShoot   = loadIcon("target")
	iconPass    = loadIcon("send")
	iconSprint  = loadIcon("zap")
	iconSteal   = loadIcon("shield")
	iconShirt   = loadIcon("shirt")
	iconPalette = loadIcon("palette")
	iconPencil  = loadIcon("pencil")
	iconEraser  = loadIcon("eraser")
	iconFill    = loadIcon("paint-bucket")
	iconUndo    = loadIcon("undo-2")
	iconMirror  = loadIcon("flip-horizontal-2")
	iconFlag    = loadIcon("flag")
	iconCart    = loadIcon("shopping-cart")
	iconCoins   = loadIcon("coins")
	iconDrum    = loadIcon("drum")
	iconTrophy  = loadIcon("trophy")
	iconBuy     = loadIcon("user-plus")
	iconSell    = loadIcon("user-minus")
	iconTrash   = loadIcon("trash-2")
	iconKeys    = loadIcon("keyboard")
	iconStar    = loadIcon("star")
	iconLock    = loadIcon("lock")
	iconGrid    = loadIcon("layout-grid")
	iconImage   = loadIcon("image")
	iconNext    = loadIcon("arrow-right")
	iconHand    = loadIcon("hand")
	iconBoots   = loadIcon("footprints")
	iconHeart   = loadIcon("heart-pulse")
	iconShuffle = loadIcon("shuffle")
	iconDelete  = loadIcon("delete")
	iconParty   = loadIcon("party-popper")
	iconCap     = loadIcon("graduation-cap")
	iconCrown   = loadIcon("crown")
	iconGlobe   = loadIcon("globe")
	iconWifi    = loadIcon("wifi")
	iconLeave   = loadIcon("log-out")
	iconBomb    = loadIcon("bomb")
)

type iconKey struct {
	icon icon
	px   int
}

// traitIcons oyuncu yeteneklerinin işaretleridir.
var traitIcons = [sim.TraitCount]icon{
	sim.Rocket: iconShoot, sim.Dribbler: iconBoots, sim.Wall: iconSteal, sim.Engine: iconHeart,
	sim.Maestro: iconPass, sim.Cat: iconHand, sim.Cool: iconEye, sim.Wind: iconSprint,
}

// iconCache ikonları ekrandaki piksel boyutlarıyla saklar. Büyütülüp
// küçültülmedikleri için her çözünürlükte keskin dururlar.
var iconCache = map[iconKey]*ebiten.Image{}

// Pencere boyutu değiştikçe yeni boyutlar eklenir; dolunca baştan başlanır.
const iconCacheMax = 256

func (i icon) image(px int) *ebiten.Image {
	key := iconKey{i, px}
	if img, ok := iconCache[key]; ok {
		return img
	}
	if len(iconCache) >= iconCacheMax {
		clear(iconCache)
	}
	var img *ebiten.Image
	if rgba, err := i.raster(px); err != nil {
		log.Printf("ikon çizilemedi: %v", err)
	} else {
		img = ebiten.NewImageFromImage(rgba)
	}
	iconCache[key] = img
	return img
}

// sign ikonlu bir yazıdır.
type sign struct {
	icon  icon
	label string
}

// icon merkezi (x, y) olan, size boyunda bir ikon çizer.
func (c canvas) icon(i icon, x, y, size float64, clr color.Color) {
	px := int(math.Round(size * c.scale))
	if i == "" || px < 1 {
		return
	}
	img := i.image(px)
	if img == nil {
		return
	}
	cx, cy := c.xy(x, y)
	op := &ebiten.DrawImageOptions{}
	// Tam piksele oturt, yoksa çizgiler bulanır.
	op.GeoM.Translate(math.Round(float64(cx)-float64(px)/2), math.Round(float64(cy)-float64(px)/2))
	op.ColorScale.ScaleWithColor(clr)
	c.img.DrawImage(img, op)
}
