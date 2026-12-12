package naolib

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func SiriLite(endpoint string, params []string) (contents []byte, err error) {
	params = append(params, "api-key="+SiriApiKey)

	url := fmt.Sprintf("%s/gateway/sem/realtime/siri/2.0/%s.json?%s", BaseUrl, endpoint, strings.Join(params, "&"))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return
	}
	req.Header.Add("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func Gtfsrt(endpoint string) (contents []byte, err error) {
	url := fmt.Sprintf("%s/gateway/semgtfsrt/realtime/%s/NAOLIBORG", BaseUrl, endpoint)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return
	}
	req.Header.Add("Accept", "application/x-protobuf")
	req.Header.Add("X-Gravitee-Api-Key", GtfsApiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
