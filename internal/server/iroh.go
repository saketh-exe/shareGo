package server

import (
	"log"
	"fmt"
	"net/http"
	"github.com/saketh-exe/shareGO/internal"
	iroh "git.coopcloud.tech/decentral1se/iroh-go"
	"strings"
	"io"
)

var alpn = []byte("goSend/1")

// ConnectIroh dials the remote peer identified by targetNodeID
func ConnectIroh(mms string) {
	log.Println("Starting Iroh endpoint...")

	preset := iroh.PresetN0()
	opts := iroh.EndpointOptions{
		Preset: &preset,
		Alpns:  &[][]byte{alpn},
	}

	endpoint, err := iroh.EndpointBind(opts)
	if err != nil {
		log.Fatalln("Error creating endpoint:", err)
	}
	defer endpoint.Close()

	endpoint.Online()
	log.Println("Local Endpoint ID:", endpoint.Id())
	
	matchMakingString := fmt.Sprintf(`{"mms":"%s"}`,mms)
	resp,err := http.Post(internal.RelayServer+"/getIrohTicket","application/json",strings.NewReader(matchMakingString))
	if err != nil{
		log.Println("Error Sending Ticket to relay server")
		return
	}
	if resp.StatusCode != 200{
		log.Println("Some Error with relay Server")
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	targetNodeID := string(body)

	// 1. Parse target Node ID string
	remoteID, err := iroh.EndpointIdFromString(targetNodeID)
	if err != nil {
		log.Fatalln("Invalid remote NodeID:", err)
	}

	// 2. Connect to the peer via relay/P2P
	log.Printf("Connecting to peer: %s\n", targetNodeID)
	addr := iroh.NewEndpointAddr(remoteID, nil, nil)
	conn, err := endpoint.Connect(addr, alpn)
	if err != nil {
		log.Fatalln("Error connecting to peer:", err)
	}
	log.Println("Connected to peer successfully!")
	StartServer(conn)

}