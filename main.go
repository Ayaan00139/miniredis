package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	// middleware "github.com/Ayaan00139/miniredis/Stores/MiddleWare"
	store "github.com/Ayaan00139/miniredis/Stores/Store"
	engine "github.com/Ayaan00139/miniredis/Stores/engine"
)

var startSize int64

//Get time: 2.079607361s before RW lock
//Get time:2.015039168s after RW lock

func main() {
	Values := engine.NewStore(100000)
	if info, err := os.Stat("appendonly.aof"); err == nil {
		startSize = info.Size()
	} // before everything store the size of the append only file that exists
	err := engine.ReadOnBoot(Values)
	if err != nil {
		fmt.Println(err)
	}
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		engine.Save(startSize, nil)
		os.Exit(0)
	}()

	mode := flag.String("mode", "server", "run as 'server' or 'cli'")
	flag.Parse()

	if *mode == "cli" {
		engine.Cli(Values, startSize)
	} else{
		engine.Tcp(Values)
	}
	Values.Report()
}

func SetKeyWithEncryption(store store.Methods, key, value string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(value))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}
	return store.Get(key)
}

