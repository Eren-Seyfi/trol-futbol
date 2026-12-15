// Package mobile oyunun Android ve iOS girişidir; `make android` ve
// `make ios` bu paketi telefon kütüphanesine çevirir.
package mobile

import (
	"github.com/hajimehoshi/ebiten/v2/mobile"

	"futbol/game"
	"futbol/online"
)

func init() { mobile.SetGame(game.New(false)) }

// Back telefonun geri hareketini oyuna iletir.
func Back() { game.Back() }

// SetDir ayarların kaydedileceği klasördür; ekran açılmadan çağrılmalıdır.
func SetDir(dir string) { game.SetDir(dir) }

// Suspend uygulama arka plana geçerken çağrılır.
func Suspend() { game.Suspend() }

// SetAddrs telefonun ağ adreslerini verir (virgülle ayrılmış); yerel ağdaki
// odalar bunlarla aranır.
func SetAddrs(list string) { online.SetAddrs(list) }
