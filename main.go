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
	"slices"
	"time"

	"github.com/pin/tftp/v3"
)

type Request struct {
	Command    string   `json:"command"`
	RootDir    string   `json:"rootDir"`
	Mode       string   `json:"mode"`
	Port       string   `json:"port"`
	MaxSizeMB  int64    `json:"maxSizeMB"`
	TimeoutSec int      `json:"timeoutSec"`
	Retries    int      `json:"retries"`
	AllowedIPs []string `json:"allowedIPs"`
	File       string   `json:"file"`
	Path       string   `json:"path"`
}
type Response struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Path    string `json:"path,omitempty"`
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
var allowedIPs []string

func isAllowed(ip string) bool {
	if len(allowedIPs) == 0 { // no list: allow everyone
		return true
	}
	return slices.Contains(allowedIPs, ip) // is ip in the list?
}

func validateFilename(rootDir, filename string) (string, error) {
	if !filepath.IsLocal(filename) {
		return "", fmt.Errorf("filename is not local")
	}
	return filepath.Join(rootDir, filename), nil
}

// "library, read from this file and send it to the client":
func readHandler(filename string, rf io.ReaderFrom) error {

	client := ""
	if t, ok := rf.(tftp.OutgoingTransfer); ok {
		addr := t.RemoteAddr()
		client = addr.IP.String()
	}
	if !isAllowed(client) {
		log.Printf("%s GET %s FAILED: client not allowed", client, filename)
		return errors.New("client not allowed")
	}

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
	log.Printf("%s GET %s %d bytes OK", client, filename, n)
	return nil
}

func writeHandler(filename string, wf io.WriterTo) error {

	client := ""
	if t, ok := wf.(tftp.IncomingTransfer); ok {
		addr := t.RemoteAddr()
		client = addr.IP.String()
	}

	path, err := validateFilename(rootDir, filename)
	if err != nil {
		log.Printf("%s PUT %s FAILED: %v", client, filename, err)
		return err
	}
	if !isAllowed(client) {
		log.Printf("%s PUT %s FAILED: client not allowed", client, filename)
		return errors.New("client not allowed")
	}
	file, err := os.CreateTemp(rootDir, "upload-*")
	if err != nil {
		log.Printf("%s PUT %s FAILED: %v", client, filename, err)
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	n, err := wf.WriteTo(&limitWriter{w: file, limit: maxSize})
	if err != nil {
		log.Printf("%s PUT %s FAILED: %v", client, filename, err)
		return err
	}

	if err := os.Rename(file.Name(), path); err != nil {
		log.Printf("%s PUT %s FAILED: %v", client, filename, err)
		return err
	}

	log.Printf("%s PUT %s %d bytes OK", client, filename, n)
	return nil
}

func fetchFile(name, port string) (string, error) {
	client, err := tftp.NewClient("127.0.0.1:" + port)
	if err != nil {
		return "", err
	}
	transfer, err := client.Receive(name, "octet") // "GET name"
	if err != nil {
		return "", err
	}
	out, err := os.CreateTemp("", "download-*")
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := transfer.WriteTo(out); err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}
func storeFile(name, sourcePath, port string) error {
	// open the file we want to send
	file, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer file.Close()

	client, err := tftp.NewClient("127.0.0.1:" + port)
	if err != nil {
		return err
	}

	transfer, err := client.Send(name, "octet") // "PUT name"
	if err != nil {
		return err
	}

	_, err = transfer.ReadFrom(file) // send the contents
	return err
}

func main() {

	var server *tftp.Server
	var activePort string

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
			allowedIPs = req.AllowedIPs
			fmt.Fprintln(os.Stderr, "allowedIPs:", allowedIPs)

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
			allowedIPs = req.AllowedIPs
			fmt.Fprintln(os.Stderr, "allowedIPs:", allowedIPs)
			if req.Mode == "download" {
				write = nil // no uploads
			}
			if req.Mode == "upload" {
				read = nil // no downloads
			}
			fmt.Fprintln(os.Stderr, "mode is:", req.Mode)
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
			activePort = port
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

		case "status":
			if server != nil {
				res := Response{Status: "running"}
				json.NewEncoder(os.Stdout).Encode(res)
			} else {
				res := Response{Status: "stopped"} // changed
				json.NewEncoder(os.Stdout).Encode(res)
			}
		case "get":
			res := Response{Status: "error", Message: "server is not running"}
			if server != nil {
				path, err := fetchFile(req.File, activePort)
				if err != nil {
					res.Message = err.Error()
				} else {
					res = Response{Status: "ok", Path: path}
				}
			}
			json.NewEncoder(os.Stdout).Encode(res)
		case "put":
			res := Response{Status: "error", Message: "server is not running"}
			if server != nil {
				err := storeFile(req.File, req.Path, activePort)
				if err != nil {
					res.Message = err.Error()
				} else {
					res = Response{Status: "ok"}
				}
			}
			json.NewEncoder(os.Stdout).Encode(res)
		}

	}

}
