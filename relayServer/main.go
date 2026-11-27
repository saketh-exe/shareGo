package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	redis "github.com/redis/go-redis/v9"
)

var rdb *redis.Client

const TTL = time.Minute * 2

type IROH_TICKET_REQUEST struct {
	Ticket	string `json:"irohConnectionTicket"`
}
type MMS_REQUEST struct {
	MatchMakingString string `json:"mms"`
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
	var connectionTicket IROH_TICKET_REQUEST
	ctx := req.Context()


	err := json.NewDecoder(req.Body).Decode(&connectionTicket)	
	if  err != nil || connectionTicket.Ticket == "" {
		log.Println(err)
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

// TODO: Strict deletion for now , might have to consider giving is grace period.
func getIrohTicket(res http.ResponseWriter,r *http.Request) {
	var req MMS_REQUEST
	ctx := r.Context()
	err := json.NewDecoder(r.Body).Decode(&req)
	matchMakingString := strings.Trim(req.MatchMakingString," ")
	if err != nil || matchMakingString == "" {
		http.Error(res,"INVALID JSON",http.StatusBadRequest)
		return
		} 

	
	value,err := rdb.GetDel(ctx,"mms:"+matchMakingString).Result()
	if err != nil {
		http.Error(res,"The Session might have expried",http.StatusUnauthorized)
		return
	}
	_,err = rdb.Del(ctx,"ticketHash:"+hash(value)).Result()
	if err != nil {
		http.Error(res,"INTERNAL ERROR",http.StatusInternalServerError)
		return
	}
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(value))
}
func main() {
	server := http.NewServeMux()
	server.HandleFunc("GET /", healthCheck)
	server.HandleFunc("POST /setIrohTicket", setIrohTicket)
	server.HandleFunc("POST /getIrohTicket", getIrohTicket)
	
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()
	checkRedis()

	log.Println("Server Started at Port 2020")
	log.Fatal(http.ListenAndServe(":2020", server))
}
