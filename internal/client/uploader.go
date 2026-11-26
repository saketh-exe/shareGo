package client

import (
	"encoding/json"
	"io"
	"log"
	"os"

	iroh "git.coopcloud.tech/decentral1se/iroh-go"
	"github.com/saketh-exe/shareGO/internal"
)

type sendStreamWriter struct {
	s *iroh.SendStream
}

func (w sendStreamWriter) Write(p []byte) (int, error) {
	err := w.s.WriteAll(p) // calls the real stream's Write (returns uint64)
	if err != nil{
		return 0,err
	}
	return len(p), err     // converts uint64 -> int for io.CopyBuffer
}

func sendFile(fileData FileMetadata,conn *iroh.SendStream){
	log.Println("sending File")

	
	defer conn.Destroy()

	fileDataJson,err := json.Marshal(fileData)
	if err != nil {
		log.Printf("Couldn't convert %v into json",fileData)
		return
	}
	if _, err := conn.Write(fileDataJson); err != nil {
		log.Printf("Failed writing file metadata: %v", err)
		return
	}
	if _, err := conn.Write([]byte("\n")); err != nil {
		log.Printf("Failed writing metadata newline: %v", err)
		return
	}
	file,err :=  os.Open(fileData.Path)
	if err != nil{
		log.Println("Can't open the path")
		return
	}

	defer file.Close()
	log.Printf("Steaming : %s\n",fileData.FileName)
	buf := make([]byte, internal.BufferSize) 
	_, err = io.CopyBuffer(sendStreamWriter{s:conn},file, buf)
	if err != nil{
		log.Printf("ERROR sending file data: %#v \n", err)
		return
	}
	log.Printf("FILE: %s SENT SUCCESSFULLY",fileData.FileName)

}