package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	redis "github.com/redis/go-redis/v9"
)

var rdb *redis.Client

// HEALTH CHECKS 
func healthCheck(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type","application/json")
	res.Write([]byte(`{"Status" : "Server is Running"}`))
}

func checkRedis() {
	err := rdb.Ping(context.Background()).Err()
	if err != nil{
		log.Fatal("Redis is not running")
	}
	log.Println("Redis is running!")
}

// Redis Endpoints
type IROH_TICKET struct {

	Ticket string `json:"irohConnectionTicket"`
	MatchmakingString string `json:"MMS"`
}
func setIrohTicket(res http.ResponseWriter, req *http.Request) {
	var connectionTicket IROH_TICKET
	ctx :=  req.Context()
	err := json.NewDecoder(req.Body).Decode(&connectionTicket)

	if err != nil {
		http.Error(res,"INVALID JSON",http.StatusBadRequest)
		return
	}

	redisResult,err := rdb.Exists(ctx,connectionTicket.MatchmakingString).Result()
	if redisResult == 1{
		http.Error(res,"INVALID JSON",http.StatusBadRequest)
		return
	}
	rdb.Set(ctx,connectionTicket.MatchmakingString,connectionTicket.Ticket,time.Minute * 2)
	res.WriteHeader(http.StatusOK)
	res.Write([]byte("Success Please Share the MatchMaking String to your Friend!!"))
}


func main() {
	server := http.NewServeMux()
	server.HandleFunc("GET /", healthCheck)
	server.HandleFunc("POST /setIrohTicket",setIrohTicket)

	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()
	checkRedis()
	
	log.Println("Server Started at Port 2020")
	log.Fatal(http.ListenAndServe(":2020",server))
}
