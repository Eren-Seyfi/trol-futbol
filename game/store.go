//go:build !js

package game

import (
	"os"
	"path/filepath"
)

// canQuit Esc ile menüden çıkılabildiğini söyler; tarayıcıda sekme kapatılır.
const canQuit = true

func defaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "futbol", "ayarlar.json"), nil
}

func readFile(path string) ([]byte, error) { return os.ReadFile(path) }

// writeFile önce geçici dosyaya yazar: yarıda kesilirse eski kayıt bozulmaz.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func setAside(path string) error { return os.Rename(path, path+".bozuk") }

// pageHost web sürümünü veren sunucudur; masaüstünde ve telefonda yoktur.
func pageHost() string { return "" }
