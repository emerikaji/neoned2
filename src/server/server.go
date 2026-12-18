package server

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/emerikaji/neoned2/naolib"
	"github.com/emerikaji/neoned2/web"
	"github.com/valkey-io/valkey-go"
)

//go:embed public
var public embed.FS

var cache = &naolib.Cache{}

func New(client valkey.Client) (server *http.Server) {
	cache.DB = client

	staticFS, err := fs.Sub(public, "public")
	if err != nil {
		log.Fatalf("failed to sub embedded web fs: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", Index)
	mux.Handle("GET /static/", http.FileServer(http.FS(staticFS)))
	mux.HandleFunc("GET /stops/nearby", NearbyStops)
	mux.HandleFunc("GET /stops/search", SearchStops)
	mux.HandleFunc("GET /stops/none", EmptyArrivals)
	mux.HandleFunc("GET /stops/{id}/arrivals", StopArrivals)

	return &http.Server{
		Addr:              ":3000",
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

func Index(w http.ResponseWriter, r *http.Request) {
	err := web.Layout().Render(w)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
