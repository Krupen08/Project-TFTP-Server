package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"

	"github.com/pin/tftp/v3"
)

type Request struct {
	Command string `json:"command"`
	RootDir string `json:"rootDir"`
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
		return err
	}
	fmt.Println("reading from " + path)
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = rf.ReadFrom(file)
	if err != nil {
		return err
	}

	return nil
}

func writeHandler(filname string, wf io.WriterTo) error {
	path, err := validateFilename(rootDir, filname)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(rootDir, "upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	_, err = wf.WriteTo(&limitWriter{w: file, limit: 10 * 1024 * 1024})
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
		if err != nil {
			fmt.Println("Error decoding request:", err)
			return
		}
		switch req.Command {
		case "start":
			if req.RootDir != "" {
				rootDir = req.RootDir
			}
			fmt.Println("rootDir is now:", rootDir)
			conn, err := net.ListenPacket("udp", ":6969")
			if err != nil {
				fmt.Println("Error listening:", err)
				continue

			}
			server = tftp.NewServer(readHandler, writeHandler)
			go server.Serve(conn)
			fmt.Print("Started")

		case "stop":
			if server != nil {
				server.Shutdown()
				server = nil
				fmt.Print("Stopped")
			}
		}

	}

}
