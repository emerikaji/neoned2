package server

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/emerikaji/neoned2/naolib"
	"github.com/emerikaji/neoned2/stops"
	"github.com/emerikaji/neoned2/util"
	"github.com/valkey-io/valkey-go"
)

//go:embed web
var embeddedWeb embed.FS

var (
	cache = &naolib.Cache{}
	tmpl  *template.Template
)

type nearbyStopResult struct {
	Stop       *stops.Stop
	DistanceKm float64
}

type stopListData struct {
	Items    []nearbyStopResult
	EmptyMsg string
}

type arrivalRow struct {
	Line        string
	Destination string
	Subtitle    string
	Countdown   string
}

type arrivalsData struct {
	Stop     *stops.Stop
	Arrivals []arrivalRow
	EmptyMsg string
}

func init() {
	var err error
	tmpl, err = template.New("").Funcs(template.FuncMap{
		"formatKm": func(km float64) string {
			return strconv.FormatFloat(km, 'f', 2, 64) + " km"
		},
	}).ParseFS(embeddedWeb, "web/templates/*.html", "web/templates/partials/*.html")
	if err != nil {
		log.Fatalf("failed to parse templates: %v", err)
	}
}

func New(client valkey.Client) (server *http.Server) {
	cache.DB = client

	staticFS, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		log.Fatalf("failed to sub embedded web fs: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", Index)
	mux.Handle("GET /static/", http.FileServer(http.FS(staticFS)))
	mux.HandleFunc("GET /stops/nearby", NearbyStops)
	mux.HandleFunc("GET /stops/search", SearchStops)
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

func renderTemplate(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s error: %v", name, err)
		http.Error(w, "Template rendering error", http.StatusInternalServerError)
	}
}

func Index(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "index.html", nil)
}

func NearbyStops(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, errLat := strconv.ParseFloat(q.Get("lat"), 64)
	lon, errLon := strconv.ParseFloat(q.Get("lon"), 64)
	if errLat != nil || errLon != nil || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		http.Error(w, "Invalid coordinates", http.StatusBadRequest)
		return
	}

	center := stops.Cell{
		X: int(math.Floor(lon * 100)),
		Y: int(math.Floor(lat * 100)),
	}

	seen := make(map[string]bool)
	var candidates []nearbyStopResult

	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			cell := stops.Cell{X: center.X + dx, Y: center.Y + dy}
			for _, st := range stops.ByLocation[cell] {
				if st == nil || seen[st.ID] {
					continue
				}
				seen[st.ID] = true
				candidates = append(candidates, nearbyStopResult{
					Stop:       st,
					DistanceKm: util.HaversineKm(lat, lon, st.Latitude, st.Longitude),
				})
			}
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].DistanceKm < candidates[j].DistanceKm
	})

	if len(candidates) > 8 {
		candidates = candidates[:8]
	}

	renderTemplate(w, "stop_list", stopListData{
		Items:    candidates,
		EmptyMsg: "No nearby stops found in your immediate area.",
	})
}

func SearchStops(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))
	if query == "" {
		renderTemplate(w, "stop_list", stopListData{
			EmptyMsg: "Type a stop name to search Naolib stops.",
		})
		return
	}

	var matches []nearbyStopResult
	for _, st := range stops.Alphabetical {
		if st == nil {
			continue
		}
		if strings.Contains(strings.ToLower(st.Name), query) {
			matches = append(matches, nearbyStopResult{
				Stop:       st,
				DistanceKm: -1,
			})
			if len(matches) >= 15 {
				break
			}
		}
	}

	renderTemplate(w, "stop_list", stopListData{
		Items:    matches,
		EmptyMsg: "No matching stops found.",
	})
}

func StopArrivals(w http.ResponseWriter, r *http.Request) {
	stopID := r.PathValue("id")
	st, ok := stops.ByID[stopID]
	if !ok {
		http.Error(w, "Stop not found", http.StatusNotFound)
		return
	}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		arrivals []stops.Arrival
		anyErr   bool
	)

	targets := st.Quays
	if len(targets) == 0 {
		targets = []*stops.Quay{{ID: st.ID, Name: st.Name}}
	}

	for _, q := range targets {
		if q == nil {
			continue
		}
		wg.Add(1)
		go func(quay *stops.Quay) {
			defer wg.Done()

			siriResp, err := cache.StopMonitoring(r.Context(), quay.ID)
			if err != nil {
				mu.Lock()
				anyErr = true
				mu.Unlock()
				return
			}

			parsed := stops.ExtractArrivals(siriResp)
			mu.Lock()
			arrivals = append(arrivals, parsed...)
			mu.Unlock()
		}(q)
	}
	wg.Wait()

	sort.Slice(arrivals, func(i, j int) bool {
		if arrivals[i].ExpectedTime == "" {
			return false
		}
		if arrivals[j].ExpectedTime == "" {
			return true
		}
		return arrivals[i].ExpectedTime < arrivals[j].ExpectedTime
	})

	now := time.Now()
	rows := make([]arrivalRow, 0, len(arrivals))
	for _, a := range arrivals {
		subtitle := a.Direction
		if subtitle == "" {
			subtitle = a.ArrivalStatus
		}
		rows = append(rows, arrivalRow{
			Line:        a.Line,
			Destination: a.Destination,
			Subtitle:    subtitle,
			Countdown:   util.FormatCountdown(a.ExpectedTime, now),
		})
	}

	emptyMsg := "No upcoming departures reported right now."
	if anyErr {
		emptyMsg = "Unable to load live departures from Naolib right now."
	}

	renderTemplate(w, "arrivals", arrivalsData{
		Stop:     st,
		Arrivals: rows,
		EmptyMsg: emptyMsg,
	})
}
