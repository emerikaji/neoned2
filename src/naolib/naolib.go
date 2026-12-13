package naolib

const (
	ProductionUrl = "https://api.okina.fr"
	StagingUrl    = "https://api.staging.okina.fr"
)

var BaseUrl = StagingUrl
var SiriApiKey string
var GtfsApiKey string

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
