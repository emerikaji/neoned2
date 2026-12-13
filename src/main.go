package main

import (
	"log"
	"os"

	"github.com/emerikaji/neoned2/naolib"
	"github.com/emerikaji/neoned2/server"
	"github.com/joho/godotenv"
	"github.com/valkey-io/valkey-go"
)

func init() {
	if len(os.Args) > 1 {
		if os.Args[1] == "local" {
			err := godotenv.Load()
			if err != nil {
				panic(err)
			}
		}
	}

	if os.Getenv("PRODUCTION") == "true" {
		naolib.BaseUrl = naolib.ProductionUrl
	}
	naolib.SiriApiKey = os.Getenv("SIRI_API_KEY")
	naolib.GtfsApiKey = os.Getenv("GTFSRT_API_KEY")
}

func main() {
	client, err := valkey.NewClient(valkey.MustParseURL(os.Getenv("VALKEY_URL")))
	if err != nil {
		panic(err)
	}

	log.Println("Connected to Valkey.")

	s := server.New(client)

	log.Println("Listening on port 3000.")
	log.Println(s.ListenAndServe())
	log.Println("Shutting down.")
	log.Println(s.Close())
}
