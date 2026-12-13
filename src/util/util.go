package util

import (
	"fmt"
	"math"
	"time"
)

const EarthRadiusKm = 6371.0

func HaversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	rLat1 := lat1 * math.Pi / 180
	rLat2 := lat2 * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rLat1)*math.Cos(rLat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return EarthRadiusKm * c
}

func FormatCountdown(rawTime string, now time.Time) string {
	t, err := time.Parse(time.RFC3339, rawTime)
	if err != nil {
		return "Scheduled"
	}
	mins := int(math.Round(t.Sub(now).Minutes()))
	switch {
	case mins <= 0:
		return "Due"
	case mins < 60:
		return fmt.Sprintf("%d min", mins)
	default:
		return t.Local().Format("15:04")
	}
}
