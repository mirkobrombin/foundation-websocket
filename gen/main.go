// gen checks the websocket package against gobwas/ws.
//
//	go run . > ../testdata/vectors.txt
//	go run . check < report
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/gobwas/ws"
)

type recorded struct {
	net.Conn
	written bytes.Buffer
}

func (r *recorded) Write(p []byte) (int, error) {
	r.written.Write(p)
	return r.Conn.Write(p)
}

func handshake() (string, string) {
	client, server := net.Pipe()
	record := &recorded{Conn: client}
	done := make(chan string)
	go func() {
		reply := &recorded{Conn: server}
		if _, err := ws.Upgrade(reply); err != nil {
			panic(err)
		}
		done <- reply.written.String()
	}()
	dialer := ws.Dialer{NetDial: func(context.Context, string, string) (net.Conn, error) { return record, nil }}
	if _, _, _, err := dialer.Dial(context.Background(), "ws://192.168.1.20:7300/signal"); err != nil {
		panic(err)
	}
	response := <-done
	return record.written.String(), response
}

func masked(frame ws.Frame) []byte {
	var out bytes.Buffer
	if err := ws.WriteFrame(&out, ws.MaskFrameInPlace(frame)); err != nil {
		panic(err)
	}
	return out.Bytes()
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "check" {
		check()
		return
	}
	request, response := handshake()
	accept := ""
	for _, line := range strings.Split(response, "\r\n") {
		if strings.HasPrefix(strings.ToLower(line), "sec-websocket-accept:") {
			accept = strings.TrimSpace(line[len("sec-websocket-accept:"):])
		}
	}
	fmt.Printf("request %s %s\n", hex.EncodeToString([]byte(request)), accept)
	long := strings.Repeat("a long message that needs a 16-bit length. ", 10)
	var stream []byte
	stream = append(stream, masked(ws.NewTextFrame([]byte(`{"code":"123456"}`)))...)
	stream = append(stream, masked(ws.NewFrame(ws.OpText, false, []byte("first ")))...)
	stream = append(stream, masked(ws.NewPingFrame([]byte("ping")))...)
	stream = append(stream, masked(ws.NewFrame(ws.OpContinuation, false, []byte("second ")))...)
	stream = append(stream, masked(ws.NewFrame(ws.OpContinuation, true, []byte("third")))...)
	stream = append(stream, masked(ws.NewTextFrame([]byte(long)))...)
	stream = append(stream, masked(ws.NewBinaryFrame(bytes.Repeat([]byte{0, 1, 2, 255}, 20000)))...)
	stream = append(stream, masked(ws.NewCloseFrame(ws.NewCloseFrameBody(ws.StatusNormalClosure, "")))...)
	fmt.Printf("stream %s\n", hex.EncodeToString(stream))
	fmt.Printf("expect 1 %s\n", hex.EncodeToString([]byte(`{"code":"123456"}`)))
	fmt.Printf("expect 9 %s\n", hex.EncodeToString([]byte("ping")))
	fmt.Printf("expect 1 %s\n", hex.EncodeToString([]byte("first second third")))
	fmt.Printf("expect 1 %s\n", hex.EncodeToString([]byte(long)))
	fmt.Printf("expect 2 %s\n", hex.EncodeToString(bytes.Repeat([]byte{0, 1, 2, 255}, 20000)))
	fmt.Printf("expect 8 03e8\n")
}

func check() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1<<22), 1<<22)
	failed := 0
	for scanner.Scan() {
		f := strings.Fields(scanner.Text())
		if len(f) != 4 || f[0] != "frame" {
			continue
		}
		raw, _ := hex.DecodeString(f[3])
		frame, err := ws.ReadFrame(bytes.NewReader(raw))
		want, _ := hex.DecodeString(f[2])
		ok := err == nil && fmt.Sprint(int(frame.Header.OpCode)) == f[1] && frame.Header.Fin && !frame.Header.Masked && bytes.Equal(frame.Payload, want)
		fmt.Println("frame", f[1], len(want), ok)
		if !ok {
			failed++
		}
	}
	if failed > 0 {
		os.Exit(1)
	}
}
