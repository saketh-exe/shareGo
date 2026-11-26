package server

import (
	"bufio"
	"encoding/json"
	"io"
	"log"

	"os"
	"sync"
	_ "strings"
	"github.com/saketh-exe/shareGO/internal"
	iroh "git.coopcloud.tech/decentral1se/iroh-go"
)


type FileMetadata struct {
	FileName string
	FileSize int64 // fileStats.Size() is int64
	Path     string
	IsDir    bool
}

type recieveStreamReader struct {
	recv *iroh.RecvStream
}

func (reader recieveStreamReader) Read(p []byte) (int,error){
	data ,err := reader.recv.Read(uint32(len(p)))
	if err != nil {
		return 0,err
	}
	if len(data) == 0{
		return 0,io.EOF
	} 
	n := copy(p,data)
	return n,nil
}

func StartServer(conn *iroh.Connection){
	var wg sync.WaitGroup
	
	for {
		stream,err := conn.AcceptUni()
		if err != nil {
			// stream ended
			log.Printf("no more streams: %v",err)
			break
		}
		wg.Add(1)
		go func(s *iroh.RecvStream){
			defer wg.Done()
			defer s.Destroy()
			fileReciver(s)
		}(stream)
	}
	wg.Wait()
	
}

func fileReciver(stream *iroh.RecvStream){
	reader := bufio.NewReaderSize(recieveStreamReader{recv: stream},internal.BufferSize)

	rawfileMetadata,err := reader.ReadString('\n')
	if err != nil{log.Println("Error reading metadata")}

	var fileMetadata FileMetadata
	json.Unmarshal([]byte(rawfileMetadata),&fileMetadata)
	
	fileName := fileMetadata.FileName
	fileSize := fileMetadata.FileSize
	sizeInGB := float64(fileSize) / 1_073_741_824
	log.Printf("Receiving File %s , Size : %.2f GB",fileName,sizeInGB )
	
	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {log.Println("Error Creating new File")}	
	defer file.Close()
	
	buf := make([]byte, internal.BufferSize)

// 3. Copy using the custom buffer while keeping the strict size limit
	written , err := io.CopyBuffer(file, reader, buf)
	if err != nil || written != fileSize { // Transmission has stopped
		file.Close()
		os.Remove(file.Name())
		log.Printf("Transmission Failed for file %s , Deleting Partial File....",fileName)
		return
	}
	
	log.Printf("Received File %s , Written Size : %.2f GB",fileName,float64(written)/1_073_741_824 )
	
	}


