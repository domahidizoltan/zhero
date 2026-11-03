// Package main is for starting the server
package main

import (
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/domahidizoltan/zhero/server"
)

func main() {
	srv := server.New()
	// Set absolute path so config.yaml and database file are resolved correctly
	absPath, _ := filepath.Abs(".")
	srv.SetAbsolutePath(absPath + "/")
	srv.Start()
	quitCh := make(chan os.Signal, 1)
	signal.Notify(quitCh, syscall.SIGINT, syscall.SIGTERM)

	<-quitCh
	srv.Stop()
}
