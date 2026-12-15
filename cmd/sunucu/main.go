// Sunucu ekransız oyun sunucusudur: odaları tutar, maçları oynatır. İstenirse
// oyunun web sürümünü de aynı kapıdan verir.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"

	"futbol/online"
)

func main() {
	port := flag.Int("port", online.Port, "dinlenecek TCP kapısı")
	rooms := flag.Int("oda", 50, "aynı anda açık en çok oda")
	web := flag.String("web", "", "web sürümünün klasörü (örnek: dist/web)")
	flag.Parse()

	var pages http.Handler
	if *web != "" {
		if _, err := os.Stat(filepath.Join(*web, "index.html")); err != nil {
			log.Fatalf("web sürümü yok, önce make build web: %v", err)
		}
		pages = files(*web)
	}
	s := online.NewServer(*rooms)
	if err := s.Listen(*port, true, pages); err != nil {
		log.Fatalf("sunucu açılamadı: %v", err)
	}
	fmt.Println("Sunucu açık, kapatmak için Ctrl+C. Adresi:")
	for _, host := range append([]string{"localhost"}, online.LocalAddrs()...) {
		addr := net.JoinHostPort(host, strconv.Itoa(s.Port()))
		if pages != nil {
			addr = "http://" + addr
		}
		fmt.Println("  " + addr)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	s.Close()
}

// files klasörü sunar. no-cache "sakla ama her seferinde yenisi var mı diye
// sor" demektir: yeni derleme eski sayfayla karışmaz.
func files(dir string) http.Handler {
	serve := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		serve.ServeHTTP(w, r)
	})
}
