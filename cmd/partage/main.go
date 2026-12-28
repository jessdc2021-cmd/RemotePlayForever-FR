package main

import (
	"flag"
	"fmt"
	"os"
	"partage/internal/core"
	"partage/internal/platform"
	"partage/internal/web"
	"time"
)

func main() {
	addr := flag.String("listen", "127.0.0.1:8443", "Adresse d’écoute HTTPS (exposition LAN explicite: 0.0.0.0:8443)")
	flag.Parse()
	page, e := os.ReadFile("web/guest.html")
	if e != nil {
		fmt.Fprintln(os.Stderr, "Impossible de lire web/guest.html:", e)
		os.Exit(1)
	}
	inject := platform.New()
	hub := core.New(inject, 4*time.Second)
	srv, e := web.New(hub, page)
	if e != nil {
		panic(e)
	}
	fmt.Println("Fenêtres visibles:")
	for _, x := range platform.Windows() {
		fmt.Println(" •", x)
	}
	fmt.Println("Moniteurs:")
	for _, x := range platform.Monitors() {
		fmt.Println(" •", x)
	}
	fmt.Println("Avertissement : capture vidéo, mouvement souris et manette non activés dans ce prototype.")
	if e = srv.Run(*addr); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
