package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"time"
)

// This SMTP server only collects messages in memory. It has no upstream relay.
func serveLocalSMTP(ctx context.Context, ln net.Listener, inbox *devInbox) {
	clients := make(chan struct{}, 16)
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		select {
		case clients <- struct{}{}:
			go func() {
				defer func() { <-clients }()
				defer conn.Close()
				stop := context.AfterFunc(ctx, func() { conn.Close() })
				defer stop()
				conn.SetDeadline(time.Now().Add(15 * time.Second))
				receiveSMTP(conn, inbox)
			}()
		default:
			conn.Close()
		}
	}
}

func receiveSMTP(conn net.Conn, inbox *devInbox) {
	const maxMail = 16384
	reader := bufio.NewReaderSize(conn, 1024)
	reply := func(line string) bool { _, err := fmt.Fprintf(conn, "%s\r\n", line); return err == nil }
	if !reply("220 localhost Ometsuke simulation ready") {
		return
	}
	var sender, recipient bool
	for {
		line, err := reader.ReadSlice('\n')
		if err != nil {
			return
		}
		command, arg, _ := strings.Cut(strings.TrimSpace(string(line)), " ")
		var response string
		switch strings.ToUpper(command) {
		case "EHLO", "HELO":
			sender, recipient = false, false
			response = "250 localhost"
		case "MAIL":
			if !strings.HasPrefix(strings.ToUpper(arg), "FROM:<") {
				response = "501 expected FROM"
				break
			}
			sender, recipient = true, false
			response = "250 sender accepted"
		case "RCPT":
			if !sender || !strings.HasPrefix(strings.ToUpper(arg), "TO:<") {
				response = "503 expected sender and recipient"
				break
			}
			recipient = true
			response = "250 recipient accepted"
		case "DATA":
			if !recipient {
				response = "503 expected recipient"
				break
			}
			if !reply("354 end data with a dot") {
				return
			}
			source := textproto.NewReader(reader).DotReader()
			raw, err := io.ReadAll(io.LimitReader(source, maxMail+1))
			if err != nil || len(raw) > maxMail {
				reply("552 invalid or oversized message")
				return
			}
			sender, recipient = false, false
			m, err := mail.ReadMessage(strings.NewReader(string(raw)))
			if err != nil {
				response = "554 invalid message"
				break
			}
			body, err := io.ReadAll(m.Body)
			if err != nil || len(body) == 0 {
				response = "554 invalid message body"
				break
			}
			inbox.add("email", string(body))
			response = "250 stored in simulation inbox"
		case "RSET":
			sender, recipient = false, false
			response = "250 reset"
		case "NOOP":
			response = "250 OK"
		case "QUIT":
			reply("221 closing")
			return
		default:
			response = "502 unsupported command"
		}
		if !reply(response) {
			return
		}
	}
}
