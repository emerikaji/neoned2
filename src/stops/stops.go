package stops

import (
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"strings"

	"github.com/emerikaji/neoned2/naolib"
)

type Stop struct {
	ID        string  `json:"ID"`
	Name      string  `json:"Name"`
	Latitude  float64 `json:"Latitude"`
	Longitude float64 `json:"Longitude"`
	Quays     []*Quay `json:"Quays"`
}

type Quay struct {
	ID        string  `json:"ID"`
	Name      string  `json:"Name"`
	Latitude  float64 `json:"Latitude"`
	Longitude float64 `json:"Longitude"`
	Arrivals  []Arrival
}

type Arrival struct {
	Line          string
	Direction     string
	Destination   string
	ExpectedTime  string
	ArrivalStatus string
}

type Cell struct {
	X int
	Y int
}

//go:embed stops.json
var StopJson []byte

var Alphabetical []*Stop
var ByID map[string]*Stop
var ByLocation map[Cell][]*Stop

func init() {
	err := json.Unmarshal(StopJson, &Alphabetical)
	if err != nil {
		panic(err)
	}

	slices.SortStableFunc(Alphabetical, func(a, b *Stop) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	ByID = make(map[string]*Stop, len(Alphabetical))
	ByLocation = make(map[Cell][]*Stop)

	for _, stop := range Alphabetical {
		ByID[stop.ID] = stop

		loc := Cell{
			X: int(math.Floor(stop.Longitude * 100)),
			Y: int(math.Floor(stop.Latitude * 100)),
		}

		ByLocation[loc] = append(ByLocation[loc], stop)
	}
}

func ExtractArrivals(siriResp *naolib.SiriResponse) (arrivals []Arrival) {
	if siriResp == nil {
		return
	}

	deliveries := siriResp.Siri.ServiceDelivery.StopMonitoringDelivery
	if len(deliveries) == 0 {
		return
	}

	for _, visit := range deliveries[0].MonitoredStopVisit {
		j := visit.MonitoredVehicleJourney

		line := ""
		if len(j.PublishedLineName) > 0 && j.PublishedLineName[0].Value != "" {
			line = j.PublishedLineName[0].Value
		} else if j.LineRef.Value != "" {
			line = j.LineRef.Value
			if idx := strings.LastIndex(line, ":"); idx != -1 && idx+1 < len(line) {
				line = line[idx+1:]
			}
		}
		if line == "" {
			line = "?"
		}

		dest := "Unknown destination"
		if len(j.MonitoredCall.DestinationDisplay) > 0 && j.MonitoredCall.DestinationDisplay[0].Value != "" {
			dest = j.MonitoredCall.DestinationDisplay[0].Value
		} else if len(j.DestinationName) > 0 && j.DestinationName[0].Value != "" {
			dest = j.DestinationName[0].Value
		}

		dir := ""
		if len(j.DirectionName) > 0 {
			dir = j.DirectionName[0].Value
		}

		arrivals = append(arrivals, Arrival{
			Line:          line,
			Direction:     dir,
			Destination:   dest,
			ExpectedTime:  j.MonitoredCall.ExpectedArrivalTime,
			ArrivalStatus: j.MonitoredCall.ArrivalStatus,
		})
	}

	return arrivals
}
