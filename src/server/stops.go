package server

import (
	"maps"
	"math"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/emerikaji/neoned2/stops"
	"github.com/emerikaji/neoned2/util"
	"github.com/emerikaji/neoned2/web"
)

const MaxResults = 10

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
	var candidates []web.Stop

	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			cell := stops.Cell{X: center.X + dx, Y: center.Y + dy}
			for _, st := range stops.ByLocation[cell] {
				if st == nil || seen[st.ID] {
					continue
				}
				seen[st.ID] = true
				candidates = append(candidates, web.Stop{
					ID:         st.ID,
					Name:       st.Name,
					DistanceKm: util.HaversineKm(lat, lon, st.Latitude, st.Longitude),
				})
			}
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].DistanceKm < candidates[j].DistanceKm
	})

	if len(candidates) > MaxResults/2 {
		candidates = candidates[:MaxResults/2]
	}

	err := web.SearchResults(candidates).Render(w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func SearchStops(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := strings.TrimSpace(strings.ToLower(q.Get("q")))

	if len(query) < 3 {
		return
	}

	lat, errLat := strconv.ParseFloat(q.Get("lat"), 64)
	lon, errLon := strconv.ParseFloat(q.Get("lon"), 64)
	hasCoords := errLat == nil && errLon == nil &&
		lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180

	var matches []web.Stop
	for _, st := range stops.Alphabetical {
		if st == nil {
			continue
		}
		if strings.Contains(strings.ToLower(st.Name), query) {
			dist := -1.0
			if hasCoords {
				dist = util.HaversineKm(lat, lon, st.Latitude, st.Longitude)
			}

			matches = append(matches, web.Stop{
				ID:         st.ID,
				Name:       st.Name,
				DistanceKm: dist,
			})
			if len(matches) >= MaxResults {
				break
			}
		}

	}

	if err := web.SearchResults(matches).Render(w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func EmptyArrivals(w http.ResponseWriter, r *http.Request) {
	if err := web.PlaceholderDiv("Select a stop to view departures.").Render(w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func StopArrivals(w http.ResponseWriter, r *http.Request) {
	stopID := r.PathValue("id")
	st, ok := stops.ByID[stopID]
	if !ok {
		http.Error(w, "Stop not found", http.StatusNotFound)
		return
	}

	currentView := web.View{
		StopID:      stopID,
		LineID:      r.URL.Query().Get("line"),
		DirectionID: r.URL.Query().Get("direction"),
	}

	filterByLineID := currentView.LineID != ""
	filterByDirectionID := currentView.DirectionID != ""

	tempLines := make(map[string]web.Line)
	tempDirections := make(map[string]web.Direction)
	arrivals := make([]web.Arrival, 0, len(st.Quays)) // estimate array len at one arrival per quay minimum

	for _, q := range st.Quays {
		siriResp, err := cache.StopMonitoring(r.Context(), q.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		deliveries := siriResp.Siri.ServiceDelivery.StopMonitoringDelivery
		if len(deliveries) == 0 {
			continue
		}

		now := time.Now()

		for _, visit := range deliveries[0].MonitoredStopVisit {
			j := visit.MonitoredVehicleJourney

			line := j.LineRef.Value
			direction := j.DirectionName[0].Value
			destination := j.DestinationName[0].Value

			selectedLine := currentView.LineID == line

			if _, ok := tempLines[line]; !ok {
				tempLines[line] = web.Line{
					ID:       line,
					Selected: selectedLine,
				}
			}

			if filterByLineID {
				if !selectedLine {
					continue
				}

				selectedDirection := currentView.DirectionID == direction

				if _, ok := tempDirections[direction]; !ok {
					tempDirections[direction] = web.Direction{
						ID:           direction,
						Selected:     selectedDirection,
						Destinations: []string{destination},
					}
				} else {
					existingDirection := tempDirections[direction]

					if slices.Index(existingDirection.Destinations, destination) == -1 {
						existingDirection.Destinations = append(existingDirection.Destinations, destination)

						tempDirections[direction] = existingDirection
					}
				}

				if filterByDirectionID && !selectedDirection {
					continue
				}
			}

			arrivals = append(arrivals, web.Arrival{
				Line:         line,
				Direction:    direction,
				Destination:  destination,
				ExpectedTime: j.MonitoredCall.ExpectedArrivalTime,
				Countdown:    util.FormatCountdown(j.MonitoredCall.ExpectedArrivalTime, now),
			})
		}
	}

	sort.Slice(arrivals, func(i, j int) bool {
		return arrivals[i].ExpectedTime < arrivals[j].ExpectedTime
	})

	lines := slices.SortedFunc(maps.Values(tempLines), func(a, b web.Line) int {
		return strings.Compare(a.ID, b.ID)
	})

	directions := slices.SortedFunc(maps.Values(tempDirections), func(a web.Direction, b web.Direction) int {
		return strings.Compare(a.ID, b.ID)
	})

	if err := web.Arrivals(
		st.Name,
		currentView,
		lines,
		directions,
		arrivals,
	).Render(w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
