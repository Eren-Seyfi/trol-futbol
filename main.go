// Futbol: Ebitengine ile kuş bakışı 2D futbol oyunu (masaüstü girişi).
package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/game"
)

func main() {
	silent := flag.Bool("sessiz", false, "oyunu sessiz başlat")
	shots := flag.String("screenshot", "", "bütün ekranların görüntüsünü bu klasöre yaz ve çık")
	test := flag.Bool("test", false, "test modunu aç: sınırsız para ve enerji, bütün oyuncular ve eşyalar")
	flag.Parse()
	if *test {
		game.TestMode()
	}

	ebiten.SetWindowTitle("Futbol")
	ebiten.SetWindowSize(game.Width, game.Height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if *shots != "" {
		if err := game.Screenshots(*shots); err != nil {
			log.Fatal(err)
		}
		return
	}
	ebiten.SetWindowClosingHandled(true) // oyun kapanmadan önce lig maçını yazar
	err := ebiten.RunGame(game.New(*silent))
	if err == nil || errors.Is(err, game.ErrQuit) {
		return
	}
	// Ebitengine ses aygıtı bulamazsa oyunu kapatır ve RunGame ikinci kez
	// çağrılamaz; bu yüzden oyun sessiz modda yeniden başlatılır.
	if !*silent && strings.HasPrefix(err.Error(), "audio:") {
		log.Printf("ses açılamadı, sessiz devam ediliyor: %v", err)
		err = restartSilent()
	}
	if err != nil {
		log.Fatal(err)
	}
}

func restartSilent() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "-sessiz")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
