package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"time"

	redis "github.com/redis/go-redis/v9"
)

var rdb *redis.Client

const TTL = time.Minute * 2

type IROH_TICKET struct {
	Ticket            string `json:"irohConnectionTicket"`
	MatchmakingString string `json:"MMS"`
}

// HEALTH CHECKS
func healthCheck(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")
	res.Write([]byte(`{"Status" : "Server is Running"}`))
}

func checkRedis() {
	err := rdb.Ping(context.Background()).Err()
	if err != nil {
		log.Fatal("Redis is not running")
	}
	log.Println("Redis is running!")
}

// UTILITY FUNCTIONS
func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// REDIS ENDPOINTS
func setIrohTicket(res http.ResponseWriter, req *http.Request) {
	var connectionTicket IROH_TICKET
	ctx := req.Context()

	if err := json.NewDecoder(req.Body).Decode(&connectionTicket); err != nil || connectionTicket.Ticket == "" {
		http.Error(res, "INVALID JSON", http.StatusBadRequest)
		return
	}

	ticketHashKey := "ticketHash:" + hash(connectionTicket.Ticket)

	// 1. Idempotency check (stores raw 8-char MMS, no slicing needed)
	if existingMMS, err := rdb.Get(ctx, ticketHashKey).Result(); err == nil {
		res.WriteHeader(http.StatusOK)
		res.Write([]byte(existingMMS))
		return
	}

	code := rand.Text()[:8]
	mmsKey := "mms:" + code

	// 2. Claim ticketHashKey -> code
	reverseHashCreated, err := rdb.SetNX(ctx, ticketHashKey, code, TTL).Result()
	if err != nil {
		http.Error(res, "Internal Error.", http.StatusInternalServerError)
		return
	}
	if !reverseHashCreated {
		// Another concurrent identical request won the race; return its code
		existingMMS, err := rdb.Get(ctx, ticketHashKey).Result()
		if err != nil {
			http.Error(res, "Internal Error.", http.StatusInternalServerError)
			return
		}
		res.WriteHeader(http.StatusOK)
		res.Write([]byte(existingMMS))
		return
	}

	// 3. Store mms:<code > -> Ticket (with rollback on failure)
	keyCreated, err := rdb.SetNX(ctx, mmsKey, connectionTicket.Ticket, TTL).Result()
	if err != nil || !keyCreated {
		rdb.Del(ctx, ticketHashKey)
		http.Error(res, "Please try again.", http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusOK)
	res.Write([]byte(code))
}

func main() {
	server := http.NewServeMux()
	server.HandleFunc("GET /", healthCheck)
	server.HandleFunc("POST /setIrohTicket", setIrohTicket)

	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()
	checkRedis()

	log.Println("Server Started at Port 2020")
	log.Fatal(http.ListenAndServe(":2020", server))
}
