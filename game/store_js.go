package game

import (
	"fmt"
	"io/fs"
	"syscall/js"
)

// Tarayıcıda dosya yoktur: kayıtlar localStorage'da, dosya adıyla durur.

const canQuit = false

func defaultPath() (string, error) { return "futbol/ayarlar.json", nil }

// storage gizli sekmede ya da çerezler kapalıyken hata fırlatabilir.
func storage(call string, args ...any) (v js.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("tarayıcı kaydı kapalı: %v", r)
		}
	}()
	return js.Global().Get("localStorage").Call(call, args...), nil
}

func readFile(path string) ([]byte, error) {
	v, err := storage("getItem", path)
	if err != nil {
		return nil, err
	}
	if v.IsNull() {
		return nil, fs.ErrNotExist
	}
	return []byte(v.String()), nil
}

func writeFile(path string, data []byte) error {
	_, err := storage("setItem", path, string(data))
	return err
}

func setAside(path string) error {
	v, err := storage("getItem", path)
	if err == nil {
		_, err = storage("setItem", path+".bozuk", v)
	}
	return err
}

// pageHost sayfayı veren sunucudur: cmd/sunucu hem sayfayı hem odaları sunar.
func pageHost() string {
	l := js.Global().Get("location")
	if host := l.Get("host").String(); host != "" {
		return l.Get("protocol").String() + "//" + host
	}
	return ""
}
