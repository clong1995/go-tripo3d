package tripo3d

import (
	"net/http"
	"time"

	pcolor "github.com/clong1995/go-ansi-color"
	"github.com/clong1995/go-config"
)

var prefix = "tripo3d"

var client *http.Client

var apiKey string

func init() {
	readConfig()
	newClient()
}

func newClient() {
	/*client = &tripoClient{
		apiKey:  apiKey,
		baseURL: "https://openapi.tripo3d.com/v3",
		httpClient: ,
	}*/
	client = &http.Client{
		Timeout: 35 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        1000,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     60 * time.Second,
		},
	}
}

func readConfig() {
	var exists bool
	if apiKey, exists = config.Value[string]("TRIPO3D API KEY"); !exists {
		pcolor.PrintFatal(prefix, "TRIPO3D API KEY not found")
		return
	}
}
