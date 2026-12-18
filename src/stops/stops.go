package stops

import (
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"strings"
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
