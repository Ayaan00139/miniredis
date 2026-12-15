package tests

import (
	"bufio"
	"os"
	"strings"
	"testing"

	engine "github.com/Ayaan00139/miniredis/Stores/engine"
)

func Test_ReadRESP(t *testing.T) {
	raw := "*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$5\r\nhello\r\n"
	items, err := engine.ReadRESP(bufio.NewReader(strings.NewReader(raw)))
	if err != nil {
		t.Fatalf("readRESP failed: %v", err)
	}
	want := []string{"SET", "key", "hello"}
	if len(items) != len(want) {
		t.Fatalf("got %v, want %v", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("items[%d] = %q, want %q", i, items[i], want[i])
		}
	}
}

func TestReadRESP_InvalidPrefix(t *testing.T) {
	_, err :=  engine.ReadRESP(bufio.NewReader(strings.NewReader("?bad\r\n")))
	if err == nil {
		t.Fatal("expected error for unknown RESP prefix, got nil")
	}
}

func TestSendToCmd_SetGetAndErrors(t *testing.T) {
	dir := t.TempDir()
	origDir, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	s := engine.NewStore(100)

	// SET key val
	res, errAry, err := engine.SendToCmd(s, []string{"SET", "name", "ayaan"})
	if err != nil || len(errAry) != 1 || errAry[0] != nil {
		t.Fatalf("SET failed: res=%v errAry=%v err=%v", res, errAry, err)
	}

	// GET key
	res, errAry, err = engine.SendToCmd(s, []string{"GET", "name"})
	if err != nil || len(errAry) != 1 || errAry[0] != nil {
		t.Fatalf("GET failed: res=%v errAry=%v err=%v", res, errAry, err)
	}
	if len(res) != 1 || res[0] != "ayaan" {
		t.Fatalf("GET = %v, want [ayaan]", res)
	}

	// Invalid TTL
	_, _, err = engine.SendToCmd(s, []string{"SET", "k", "v", "notanumber"})
	if err == nil {
		t.Fatal("expected error for non-integer TTL")
	}

	// Too many args
	_, _, err = engine.SendToCmd(s, []string{"SET", "a", "b", "1", "extra"})
	if err == nil {
		t.Fatal("expected error for 5 args")
	}
}
