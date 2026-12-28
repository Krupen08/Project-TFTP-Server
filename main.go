package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/pin/tftp/v3"
)

type Request struct {
	Command    string `json:"command"`
	RootDir    string `json:"rootDir"`
	Mode       string `json:"mode"`
	Port       string `json:"port"`
	MaxSizeMB  int64  `json:"maxSizeMB"`
	TimeoutSec int    `json:"timeoutSec"`
	Retries    int    `json:"retries"`
}
type Response struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}
type limitWriter struct {
	w       io.Writer
	limit   int64
	written int64
}

func (l *limitWriter) Write(p []byte) (int, error) {

	//Checking
	remaining := l.limit - l.written
	if int64(len(p)) > remaining {
		return 0, errors.New("too much data")
	}

	// Write
	n, err := l.w.Write(p)

	l.written += int64(n)

	return n, err
}

var rootDir = "tftproot"
var maxSize int64 = 10 << 20

func validateFilename(rootDir, filename string) (string, error) {
	if !filepath.IsLocal(filename) {
		return "", fmt.Errorf("filename is not local")
	}
	return filepath.Join(rootDir, filename), nil
}

// "library, read from this file and send it to the client":
func readHandler(filename string, rf io.ReaderFrom) error {
	path, err := validateFilename(rootDir, filename)

	if err != nil {

		log.Printf("GET %s FAILED: %v", filename, err)
		return err
	}
	log.Printf("Reading from %s", path)
	file, err := os.Open(path)
	if err != nil {
		log.Printf("GET %s FAILED: %v", filename, err)

		return err
	}
	defer file.Close()
	n, err := rf.ReadFrom(file)
	if err != nil {
		log.Printf("GET %s FAILED: %v", filename, err)
		return err
	}
	log.Printf("GET %s %d bytes OK", filename, n)
	return nil
}

func writeHandler(filename string, wf io.WriterTo) error {
	path, err := validateFilename(rootDir, filename)
	if err != nil {
		log.Printf("\n GET %s FAILED: %v", filename, err)
		return err
	}
	file, err := os.CreateTemp(rootDir, "upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	fmt.Fprintln(os.Stderr, "upload limit in bytes:", maxSize)
	_, err = wf.WriteTo(&limitWriter{w: file, limit: maxSize})
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
func main() {

	var server *tftp.Server

	dec := json.NewDecoder(os.Stdin)

	for {
		var req Request
		err := dec.Decode(&req)
		if err == io.EOF {
			return // input finished, leave quietly
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "\nError decoding request:", err)
			res := Response{Status: "error"}
			json.NewEncoder(os.Stdout).Encode(res)
			return
		}
		if req.Mode != "" && req.Mode != "download" && req.Mode != "upload" {
			res := Response{Status: "error", Message: "unknown mode: " + req.Mode}
			json.NewEncoder(os.Stdout).Encode(res)
			continue
		}
		switch req.Command {

		case "start":
			if req.RootDir != "" {
				rootDir = req.RootDir
			}
			fmt.Fprintln(os.Stderr, "rootDir is now:", rootDir)

			port := "6969"
			if req.Port != "" {
				port = req.Port
			}
			maxSize = 10 << 20 // default: 10 MB ( = , not := )
			if req.MaxSizeMB > 0 {
				maxSize = req.MaxSizeMB << 20 // MB -> bytes
			}

			conn, err := net.ListenPacket("udp", ":"+port)
			if err != nil {
				fmt.Fprintln(os.Stderr, "\nError listening:", err)
				res := Response{Status: "error", Message: err.Error()}
				json.NewEncoder(os.Stdout).Encode(res)
				continue

			}
			read := readHandler
			write := writeHandler

			if req.Mode == "download" {
				write = nil // no uploads
			}
			if req.Mode == "upload" {
				read = nil // no downloads
			}
			server = tftp.NewServer(read, write)

			timeout := 5 // seconds, default
			if req.TimeoutSec > 0 {
				timeout = req.TimeoutSec
			}
			retries := 5 // default
			if req.Retries > 0 {
				retries = req.Retries
			}
			server.SetTimeout(time.Duration(timeout) * time.Second)
			server.SetRetries(retries)

			go server.Serve(conn)
			res := Response{Status: "started"}
			json.NewEncoder(os.Stdout).Encode(res)

		case "stop":
			if server != nil {
				server.Shutdown()
				server = nil
				res := Response{Status: "stopped"}
				json.NewEncoder(os.Stdout).Encode(res)
			} else {
				res := Response{Status: "error", Message: "no server running"}
				json.NewEncoder(os.Stdout).Encode(res)
			}
		}

	}

}
