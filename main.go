package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pin/tftp/v3"
)

type limitWriter struct {
	w       io.Writer
	limit   int64
	written int64
}

func (l *limitWriter) Write(p []byte) (int, error) {

}

func validateFilename(rootDir, filename string) (string, error) {
	if !filepath.IsLocal(filename) {
		return "", fmt.Errorf("filename is not local")
	}
	return filepath.Join(rootDir, filename), nil
}

// "library, read from this file and send it to the client":
func readHandler(filename string, rf io.ReaderFrom) error {
	path, err := validateFilename("tftproot", filename)
	if err != nil {
		return err
	}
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
	path, err := validateFilename("tftproot", filname)
	if err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = wf.WriteTo(file)
	return err
}
func main() {

	//"Make a TFTP server." You give it your function without (),
	//because you aren't running it now. You're telling the server,
	//"when someone sends GET, call this." nil means there's nothing for PUT yet.
	server := tftp.NewServer(readHandler, writeHandler)

	//"Open port 6969 and keep waiting for clients."
	err := server.ListenAndServe(":6969")
	if err != nil {
		fmt.Println(err)
	}

}
