package main

import (
	"bufio"
	"bytes"
	"net"
	"strings"
	"testing"
	"time"
)

func followBroker(t *testing.T, code byte) (mqttConfig, chan string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	asked := make(chan string, 4)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		for {
			h, b, err := mqttRead(r)
			if err != nil {
				return
			}
			switch h {
			case 0x10:
				c.Write([]byte{0x20, 2, 0, 0})
			case 0x82:
				asked <- string(b)
				c.Write([]byte{0x90, 6, b[0], b[1], 0, 0, 0, code})
				var p bytes.Buffer
				mqttString(&p, "radio/test/vfoa/frequency")
				p.WriteString("14074000")
				mqttPacket(c, 0x31, p.Bytes()) // bewaard bericht
			case 0xE0:
				asked <- "weg"
				return
			}
		}
	}()
	return mqttConfig{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, Topic: "x"}, asked
}

func TestFollow(t *testing.T) {
	c, asked := followBroker(t, 0)
	got, up := make(chan string, 4), make(chan error, 4)
	f := startFollower(c, "radio/test/", func(n, v string) { got <- n + "=" + v }, func(e error) { up <- e })
	if s := <-asked; !strings.Contains(s, "radio/test/vfob/frequency") || !strings.Contains(s, "radio/test/tx_vfo") {
		t.Fatalf("abonnement: %q", s)
	}
	if e := <-up; e != nil {
		t.Fatal(e)
	}
	if s := <-got; s != "vfoa/frequency=14074000" {
		t.Fatal(s)
	}
	f.close()
	select {
	case s := <-asked:
		if s != "weg" {
			t.Fatal(s)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("niet afgemeld")
	}
}

func TestFollowRefused(t *testing.T) {
	c, _ := followBroker(t, 0x80)
	up := make(chan error, 4)
	f := startFollower(c, "radio/test", func(string, string) {}, func(e error) { up <- e })
	defer f.close()
	if e := <-up; e == nil || !strings.Contains(e.Error(), "weigert het topic radio/test") {
		t.Fatal(e)
	}
}
