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
	flag.Usage = func() {
		fmt.Println("miniredis - lightweight Redis clone in Go")
		fmt.Println("\nUsage:")
		fmt.Println("  go run . -mode=server   Start TCP server on :6379 (default)")
		fmt.Println("  go run . -mode=cli      Start interactive CLI")
		fmt.Println("  go run . -h             Show this help message")
		fmt.Println("\nCommands:")
		fmt.Println("  SET <key> <value> [ttl_minutes]   Set a key (optional TTL in minutes)")
		fmt.Println("  GET <key>                         Get a key's value")
		fmt.Println("  INCR <key>                        Increment an integer key by 1")
		fmt.Println("  DEL <key>                         Delete a key")
		fmt.Println("  LEN                               Show total number of keys")
		fmt.Println("  KEYS                              List all keys")
		fmt.Println("  QUIT                              Exit CLI and choose whether to save")
	}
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

