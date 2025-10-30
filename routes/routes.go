package routes

import (
	"net/http"

	"github.com/PranavDev97/golang-http-rate-limiting/handler"
)

func Init() {
	http.HandleFunc("/status", handler.Status)

	http.HandleFunc("/rate_limit", handler.RateLimit)
	http.HandleFunc("/trigger_rate_limit", handler.TriggerRateLimit)
}
