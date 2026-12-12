package data

type Quay struct {
	ID   string
	Name string
}

type Stop struct {
	ID        string
	Name      string
	Latitude  float64
	Longitude float64
	Quays     []Quay
	Distance  float64
}

type Arrival struct {
	Line          string
	Direction     string
	Destination   string
	ExpectedTime  string
	ArrivalStatus string
	QuayNumber    int
}
