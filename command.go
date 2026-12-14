package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/Ayaan00139/miniredis/Stores"
)

type Command struct {
	Op    string
	Key   string
	Value string
}

func dispatch(s *store.MetricsMiddleware, c Command, replay ...bool) (any, error) {
	if len(replay) == 0 || !replay[0] {
		f, err := os.OpenFile("appendonly.aof", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return "", err
		}
		_, err = fmt.Fprintf(f, "%s %s %s\n", c.Op, c.Key, c.Value)
		defer f.Close()
	}
	switch strings.ToUpper(c.Op) {
	case "SET":
		return "", s.Set(c.Key, c.Value)
	case "INCR":
		return s.Incr(c.Key)
	case "DEL":
		s.Delete(c.Key)
	default:
		return "", nil
	}
	return "", nil
}

func ReadOnBoot(s *store.MetricsMiddleware) error {
	f, err := os.Open("appendonly.aof")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	cmds := []Command{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() { //loops through everyline
		parts := strings.Fields(scanner.Text())
		count := len(parts)
		if count < 2 {
			continue
		} else if count == 2 {
			cmd := Command{Op: parts[0], Key: parts[1]}
			cmds = append(cmds, cmd)
		} else {
			cmd := Command{Op: parts[0], Key: parts[1], Value: parts[2]}
			cmds = append(cmds, cmd)
		}
	}
	if scanner.Err() != nil {
		return scanner.Err()
	}
	var wg sync.WaitGroup
	for _, cmd := range cmds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dispatch(s, cmd, true)
		}()
		wg.Wait()
	}

	return nil
}
