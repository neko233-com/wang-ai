// Independent local Go TLS1.3 Chat Completions fixture. No external calls.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func peer(raw *net.TCPConn, cfg *tls.Config, mode string) error {
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(3 * time.Second))
	socket := tls.Server(raw, cfg)
	if err := socket.Handshake(); err != nil {
		if mode == "wrong_ca" || mode == "wrong_name" {
			return nil
		}
		return err
	}
	if mode == "wrong_ca" || mode == "wrong_name" {
		return fmt.Errorf("unexpected authenticated peer in negative trust case")
	}
	if socket.ConnectionState().NegotiatedProtocol != "http/1.1" {
		return fmt.Errorf("ALPN mismatch")
	}
	request, err := http.ReadRequest(bufio.NewReader(socket))
	if err != nil {
		return err
	}
	if request.Method != "POST" || request.URL.Path != "/v1/chat/completions" || request.Header.Get("Authorization") != "Bearer synthetic-fixture" || request.Header.Get("Content-Type") != "application/json" || request.ContentLength < 1 || request.ContentLength > 4096 {
		return fmt.Errorf("invalid request envelope")
	}
	rawBody, err := io.ReadAll(io.LimitReader(request.Body, 4097))
	_ = request.Body.Close()
	if err != nil {
		return err
	}
	var body struct {
		Model    string `json:"model"`
		Stream   bool   `json:"stream"`
		Max      int    `json:"max_completion_tokens"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		Tools []struct {
			Type     string `json:"type"`
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		} `json:"tools"`
	}
	if json.Unmarshal(rawBody, &body) != nil || body.Model != "fixture/model" || body.Max != 64 || len(body.Messages) != 1 || body.Messages[0].Role != "user" || body.Messages[0].Content != "fixture" {
		return fmt.Errorf("invalid request JSON")
	}
	tools := mode == "tools" || mode == "missing_done" || mode == "tool_budget"
	if body.Stream != tools || (tools && (len(body.Tools) != 1 || body.Tools[0].Function.Name != "GetQuest" || request.Header.Get("Accept") != "text/event-stream")) || (!tools && (len(body.Tools) != 0 || request.Header.Get("Accept") != "application/json")) {
		return fmt.Errorf("invalid request mode")
	}
	write := func(text string) error { _, e := io.WriteString(socket, text); return e }
	reply := func(status, media, body string) error {
		return write("HTTP/1.1 " + status + "\r\nContent-Type: " + media + "\r\nContent-Length: " + strconv.Itoa(len(body)) + "\r\n\r\n" + body)
	}
	good := `{"choices":[{"index":0,"message":{"role":"assistant","content":"quest 甲"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3}}`
	switch mode {
	case "chat":
		err = reply("200 OK", "application/json; charset=utf-8", good)
	case "wrong_content":
		err = reply("200 OK", "text/html", good)
	case "bad_json":
		err = reply("200 OK", "application/json", `{"error":"PRIVATE_PROVIDER_ERROR"}`)
	case "status":
		err = reply("429 Too Many Requests", "application/json", `{"error":"PRIVATE_PROVIDER_ERROR"}`)
	case "redirect":
		err = write("HTTP/1.1 302 Found\r\nLocation: https://wrong.example.test/\r\nContent-Length: 0\r\n\r\n")
	case "oversize":
		err = write("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 9999\r\n\r\n")
	case "stall":
		time.Sleep(350 * time.Millisecond)
	case "tools", "missing_done", "tool_budget":
		text := "data: " + `{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_0","type":"function","function":{"name":"GetQuest","arguments":"{\"name\":\""}}]},"finish_reason":null}]}` + "\n\n" + "data: " + `{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"甲\"}"}}]},"finish_reason":"tool_calls"}]}` + "\n\n"
		if mode != "missing_done" {
			text += "data: [DONE]\n\n"
		}
		if err = write("HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nTransfer-Encoding: chunked\r\n\r\n"); err != nil {
			return err
		}
		// Split the multibyte name across two HTTP chunks and TLS writes.
		split := strings.Index(text, "甲") + 1
		for _, fragment := range []string{text[:split], text[split:]} {
			if err = write(fmt.Sprintf("%x\r\n", len(fragment)) + fragment + "\r\n"); err != nil {
				return err
			}
		}
		err = write("0\r\n\r\n")
	default:
		return fmt.Errorf("unexpected fixture case")
	}
	if err != nil {
		return err
	}
	_ = socket.Close()
	return nil
}
func run(bin, mode string, cfg *tls.Config) error {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer listener.Close()
	_ = listener.SetDeadline(time.Now().Add(4 * time.Second))
	if mode == "invalid_token" {
		_ = listener.SetDeadline(time.Now().Add(300 * time.Millisecond))
	}
	done := make(chan error, 1)
	go func() {
		c, e := listener.AcceptTCP()
		if mode == "invalid_token" {
			if e == nil {
				c.Close()
				done <- fmt.Errorf("invalid token dialed network")
				return
			}
			if t, ok := e.(net.Error); ok && t.Timeout() {
				done <- nil
			} else {
				done <- e
			}
			return
		}
		if e != nil {
			done <- e
			return
		}
		if e = peer(c, cfg, mode); e != nil {
			done <- e
			return
		}
		_ = listener.SetDeadline(time.Now().Add(80 * time.Millisecond))
		c, e = listener.AcceptTCP()
		if e == nil {
			c.Close()
			done <- fmt.Errorf("unexpected replay")
			return
		}
		if t, ok := e.(net.Error); !ok || !t.Timeout() {
			done <- e
			return
		}
		done <- nil
	}()
	ca := "ca.der"
	if mode == "wrong_ca" {
		ca = "wrong.der"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, mode, listener.Addr().String(), ca)
	cmd.Env = []string{"CWANG=0", "PATH="}
	output, err := cmd.CombinedOutput()
	if err != nil {
		listener.Close()
		return fmt.Errorf("%s child: %w\n%s", mode, err, output)
	}
	if err = <-done; err != nil {
		return fmt.Errorf("%s peer: %w", mode, err)
	}
	fmt.Print(string(output))
	return nil
}
func main() {
	if len(os.Args) != 2 {
		panic("expected exact client")
	}
	cert, e := tls.LoadX509KeyPair("server.pem", "server.key")
	if e != nil {
		panic(e)
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	for _, mode := range []string{"chat", "tools", "missing_done", "tool_budget", "wrong_content", "bad_json", "status", "redirect", "wrong_ca", "wrong_name", "invalid_token", "oversize", "stall"} {
		if e = run(os.Args[1], mode, cfg); e != nil {
			panic(e)
		}
	}
	fmt.Println("AI HTTPS gate: 13 modes, synthetic only, no replay or tool execution")
}
