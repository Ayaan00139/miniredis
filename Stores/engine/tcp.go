package engine
 
import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"

	middleware "github.com/Ayaan00139/miniredis/Stores/MiddleWare"
)

func ReadRESP(r *bufio.Reader) ([]string, error) {
	prefix, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	switch prefix {
	case '+', '-', ':': // this will extract digits starting with +, - or whatever
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		return []string{strings.TrimSuffix(line, "\r\n")}, nil

	case '$': // this will extract the main strings/request
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		n, err := strconv.Atoi(strings.TrimSuffix(line, "\r\n"))
		if err != nil {
			return nil, err
		}
		if n == -1 {
			return []string{""}, nil
		}
		if n < 0 || n > 16*1024*1024 {
			return nil, fmt.Errorf("invalid bulk string length: %d", n)
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		return []string{string(buf[:n])}, nil

	case '*': // this will extract the length of the words coming and then recursively call readRESP to get the values
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		count, err := strconv.Atoi(strings.TrimSuffix(line, "\r\n"))
		if err != nil || count < 0 || count > 10000 {
			return nil, fmt.Errorf("invalid array length: %d", count)
		}
		items := make([]string, count)
		for i := 0; i < count; i++ {
			res, err := ReadRESP(r)
			if len(res) > 0 { 
				items[i] = res[0]
			}
			if err != nil {
				return nil, err
			}

		}
		return items, nil

	default:
		return nil, fmt.Errorf("unknown RESP prefix: %q", prefix)
	}
}

func Tcp(store *middleware.MetricsMiddleware) {
	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatal("Cant Not Listen On Port 6379")
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println(err)
			continue
		}
		go HandleConn(conn, store)
	}
}
func HandleConn(conn net.Conn, store *middleware.MetricsMiddleware){
	defer conn.Close()

	response := bufio.NewReader(conn)
	for {
		items, err := ReadRESP(response)
		if err != nil {
			fmt.Println(err)
			return 
		}
		resAry, errAry, err := SendToCmd(store, items)
		if err != nil {
			conn.Write(fmt.Appendf(nil, "-ERR %s\r\n", err.Error()))
		} else {
			for i, value := range resAry {
				if errAry[i] != nil {
					if errStr := fmt.Sprint(errAry[i]); strings.Contains(errStr, "not found") {
						conn.Write([]byte("$-1\r\n"))
					} else {
						conn.Write(fmt.Appendf(nil, "-ERR %s\r\n", errAry[i]))
					}
				} else if v, ok := value.(int); ok {
					conn.Write(fmt.Appendf(nil, ":%d\r\n", v))
				} else {
					if value == "" {
						value = "Request SuccessFull"
					}
					conn.Write(fmt.Appendf(nil, "+%v\r\n", value))
				}
			}
		}
	}
}

func SendToCmd(store *middleware.MetricsMiddleware, items []string) ([]any, []any, error) {
	cmd := Command{}
	resAry := []any{}
	errAry := []any{}
	temp := []string{}
	cmd.Key = "" // to solve compile error
	for index, value := range items {
		if value != "\n" {
			temp = append(temp, value)
		}
		if value == "\n" || index == (len(items)-1) { // if a new command is starting, or its the last item of the range
			if len(temp) == 1 {
				cmd =  Command{Op: temp[0]}
			} else if len(temp) == 2 {
				cmd =  Command{Op: temp[0], Key: temp[1]}
			} else if len(temp) == 3 {
				cmd =  Command{Op: temp[0], Key: temp[1], Value: temp[2]}
			} else if len(temp) == 4 {
				val, err := strconv.Atoi(temp[3])
				if err != nil {
					return nil, nil, errors.New("TTL should be a time in minutes")
				}
				cmd =  Command{Op: temp[0], Key: temp[1], Value: temp[2], Ttl: val}
			} else {
				return nil, nil, errors.New("Wrong Command")
			}
			result, err :=  Dispatch(store, cmd)
			resAry = append(resAry, result)
			errAry = append(errAry, err)
			cmd =  Command{}
			temp=nil
		}
	}
	return resAry, errAry, nil
}
