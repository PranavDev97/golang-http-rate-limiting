package handler

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

func TriggerRateLimit(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var wg sync.WaitGroup
	client := &http.Client{}

	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := client.Get("http://localhost:8080/rate_limit")
			if err != nil {
				log.Println(fmt.Sprintf("error calling rate limit api on iteration %d : ", i+1), err)
			}
			resp.Body.Close()
		}()
	}

	wg.Wait()

	w.Write([]byte("Triggered 30 requests"))
	w.WriteHeader(http.StatusOK)
}

func RateLimit(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	requestID := generateRequestID()
	addTotalRequest(requestID)
	log.Printf("Request ID: %s is waiting to acquire semaphore slot", requestID)
	printTotalRequests()
	semaphore <- true
	addActiveRequest(requestID)
	printActiveRequests()

	defer func() {
		log.Printf("Request ID: %s is releasing semaphore slot", requestID)
		removeActiveRequest(requestID)
		removeTotalRequest(requestID)
		printActiveRequests()
		printTotalRequests()
		<-semaphore
		log.Printf("Request ID: %s released semaphore slot", requestID)
		addCompletedRequest(requestID)
		printCompletedRequests()
	}()

	time.Sleep(5 * time.Second)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Request ID: %s completed", requestID)))

}
