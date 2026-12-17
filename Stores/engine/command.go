package engine

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	middleware "github.com/Ayaan00139/miniredis/Stores/MiddleWare"
	store "github.com/Ayaan00139/miniredis/Stores/Store"
)

type Command struct {
	Op    	string
	Key   	string
	Value 	string
	Ttl		int
}

func Dispatch(s *middleware.MetricsMiddleware, c Command, replay ...bool) (any, error) {
	op := strings.ToUpper(c.Op)
	if len(replay) == 0 || !replay[0] {
		f, err := os.OpenFile("appendonly.aof", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return "", err
		}
		if c.Ttl <= 0{
			c.Ttl=0
		}
		if op=="DEL" || op=="SET" || op=="INCR"{
		_, err = fmt.Fprintf(f, "%s %s %s %d\n", op, c.Key, c.Value, c.Ttl)
		}

		defer f.Close()
	}
	switch op {
	case "SET":
		return "", s.Set(c.Key, c.Value, time.Duration(c.Ttl) * time.Minute)
	case "INCR":
		return s.Incr(c.Key)
	case "DEL":
		s.Delete(c.Key)
		return "Deleted Successfully", nil
	case "GET":
		return s.Get(c.Key)
	case "LEN":
		return s.Len(),nil
	case "KEYS":
		return s.Keys(),nil
	case "PING":
		return "PONG", nil
	case "REPORT":
		s.Report()
		return "Report Printed", nil
	default:
		return "", errors.New("unknown command")
	}
}

func ReadOnBoot(s *middleware.MetricsMiddleware) error {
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
		} else if count==3{
			cmd := Command{Op: parts[0], Key: parts[1], Value: parts[2]}
			cmds = append(cmds, cmd)
		}else {
			val, _ := strconv.Atoi(parts[count-1])
			cmd := Command{Op: parts[0], Key: parts[1], Value: strings.Join(parts[2:count-1], " "), Ttl: val}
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
			Dispatch(s, cmd, true)
		}()
		wg.Wait()
	}

	return nil
}

func NewStore(length int) *middleware.MetricsMiddleware {
	return middleware.NewMetricsMiddleware(middleware.LoggingMiddleware(store.BaseNewStore(length)))
}