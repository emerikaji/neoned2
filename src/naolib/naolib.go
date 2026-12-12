package naolib

import (
	"os"

	"github.com/joho/godotenv"
)

const (
	PRODUCTION_URL = "https://api.okina.fr"
	STAGING_URL    = "https://api.staging.okina.fr"
)

var BaseUrl string = STAGING_URL
var SiriApiKey string
var GtfsApiKey string

func init() {
	if err := godotenv.Load(); err != nil {
		panic(err)
	}

	if os.Getenv("PRODUCTION") == "true" {
		BaseUrl = PRODUCTION_URL
	}
	SiriApiKey = os.Getenv("SIRI_API_KEY")
	GtfsApiKey = os.Getenv("GTFSRT_API_KEY")
}

type SiriResponse struct {
	Siri struct {
		ServiceDelivery struct {
			StopMonitoringDelivery []struct {
				MonitoredStopVisit []MonitoredStop
			} `json:"StopMonitoringDelivery"`
		} `json:"ServiceDelivery"`
	} `json:"Siri"`
}

type MonitoredStop struct {
	MonitoringRef           Value
	MonitoredVehicleJourney struct {
		LineRef           Value
		PublishedLineName []LangValue
		DestinationName   []LangValue
		DirectionName     []Value
		MonitoredCall     struct {
			DestinationDisplay  []LangValue
			ExpectedArrivalTime string
			ArrivalStatus       string
			StopPointRef        Value
			StopPointName       []LangValue
		}
	}
}

type Value struct {
	Value string `json:"value"`
}

type LangValue struct {
	Value string `json:"value"`
	Lang  string `json:"lang,omitempty"`
}
