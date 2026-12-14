package engine

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	middleware "github.com/Ayaan00139/miniredis/Stores/MiddleWare"
)

func Cli(s *middleware.MetricsMiddleware, startSize int64) {
	scanner := bufio.NewScanner(os.Stdin)
	defer Save(startSize, scanner)
	for true {
		fmt.Print("\033[31m󰆼 miniredis>\033[0m ") // will give the icon like iwctl
		if !scanner.Scan() {
			break
		}
		line := scanner.Text() // will take input
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Fields(line) // will seprate the input in Op key and value
		if strings.ToUpper(parts[0]) == "QUIT" {
			return
		}
		if len(parts) < 2 {
			fmt.Println("Wrong Input")
			continue
		}
		if strings.ToUpper(parts[0]) == "SET" && len(parts) < 3 {
			fmt.Println("SET requires 2 Arguments, Pass A Value Is Required")
			continue
		}
		cmd := Command{}
		if len(parts) == 2 {
			cmd = Command{Op: parts[0], Key: parts[1]}
		} else if len(parts) == 3 {
			cmd = Command{Op: parts[0], Key: parts[1], Value: parts[2]}
		} else if len(parts) == 4 {
			if value, err := strconv.Atoi(parts[3]); err == nil {
				cmd = Command{Op: parts[0], Key: parts[1], Value: parts[2], Ttl: value}
			} else {
				fmt.Println("Wrong Time For TTl, Make Sure You Are Passing Integers For TTL")
			}
		} else {
			fmt.Println("Wrong Input")
			continue
		}
		if scanner.Err() != nil {
			fmt.Println(scanner.Err())
		}
		response, err := dispatch(s, cmd)
		if err != nil {
			fmt.Println(err)
		} else if response == "" {
			fmt.Println("Request Successfull")
		} else {
			fmt.Println(response)
		}
		continue
	}
}

func Save(startSize int64, response *bufio.Scanner) {
	for true {
		fmt.Println("Would You Like To Save The Key Value Pairs Of This Session. [Yes,No]")
		if response==nil{
			response = bufio.NewScanner(os.Stdin)
		}
		if !response.Scan() {
			break
		}
		if response.Err() != nil {
			fmt.Println(response.Err())
			continue
		}
		line := response.Text() //will take input
		parts := strings.Fields(line)
		if len(parts) != 1 {
			fmt.Println("Invalid Input")
			continue
		}
		if strings.ToUpper(parts[0]) == "YES" {
			fmt.Println("Variables Stored In A File")
			return
		} else if strings.ToUpper(parts[0]) == "NO" {
			if err := os.Truncate("appendonly.aof", startSize); err != nil {
				fmt.Println(err) // brings the append only file back to its state before session
			}
			return
		} else {
			fmt.Println("Didnt Catched The Input Can You Try Again Please ")
		}
	}
}


