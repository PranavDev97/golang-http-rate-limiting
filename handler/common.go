package handler

import (
	"log"
	"strconv"
	"sync"
)

var (
	activeRequests    int64
	totalRequests     int64
	completedRequests int64
)

var (
	activeReqIDs    = make([]string, 0)
	allReqIDs       = make([]string, 0)
	completedReqIDs = make([]string, 0)
)

var (
	muActiveReq    sync.RWMutex
	muTotalReq     sync.RWMutex
	muCompletedReq sync.RWMutex
)

var semaphore = make(chan bool, 10)

func addActiveRequest(id string) {
	muActiveReq.Lock()
	defer muActiveReq.Unlock()
	activeRequests++
	activeReqIDs = append(activeReqIDs, id)

}

func printActiveRequests() {
	muActiveReq.RLock()
	defer muActiveReq.RUnlock()
	log.Printf("active request count: %d", activeRequests)
	log.Printf("active request ids: %v", activeReqIDs)
}

func removeActiveRequest(id string) {
	muActiveReq.Lock()
	defer muActiveReq.Unlock()
	activeRequests--
	for i, reqID := range activeReqIDs {
		if reqID == id {
			activeReqIDs = append(activeReqIDs[:i], activeReqIDs[i+1:]...)
			break
		}
	}
}

func addTotalRequest(id string) {
	muTotalReq.Lock()
	defer muTotalReq.Unlock()
	totalRequests++
	allReqIDs = append(allReqIDs, id)
}

func printTotalRequests() {
	muTotalReq.RLock()
	defer muTotalReq.RUnlock()
	log.Printf("total request count: %d", totalRequests)
	log.Printf("total request ids : %v", allReqIDs)
}

func removeTotalRequest(id string) {
	muTotalReq.Lock()
	defer muTotalReq.Unlock()
	totalRequests--
	for i, reqID := range allReqIDs {
		if reqID == id {
			allReqIDs = append(allReqIDs[:i], allReqIDs[i+1:]...)
			break
		}
	}
}

func addCompletedRequest(id string) {
	muCompletedReq.Lock()
	defer muCompletedReq.Unlock()
	completedRequests++
	completedReqIDs = append(completedReqIDs, id)
}

func printCompletedRequests() {
	muCompletedReq.RLock()
	defer muCompletedReq.RUnlock()
	log.Printf("completed request count: %d", completedRequests)
	log.Printf("completed request ids : %v", completedReqIDs)
}

var requestID int
var muRequestID sync.RWMutex

func generateRequestID() string {
	muRequestID.Lock()
	defer muRequestID.Unlock()
	requestID++
	return strconv.Itoa(requestID)
}
