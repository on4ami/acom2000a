package main

import (
	"bufio"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

type sent struct {
	head           byte
	topic, payload string
}

// broker is een minimale nagebootste MQTT-broker voor een verbinding.
func broker(t *testing.T, code byte) (mqttConfig, <-chan []sent) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	out := make(chan []sent, 1)
	go func() {
		defer l.Close()
		c, _ := l.Accept()
		defer c.Close()
		r := bufio.NewReader(c)
		var got []sent
		for {
			h, b, err := mqttRead(r)
			if err != nil {
				break
			}
			if h == 0x10 {
				got = append(got, sent{h, "", string(b)})
				c.Write([]byte{0x20, 2, 0, code})
			} else if h&0xF0 == 0x30 {
				n := int(b[0])<<8 | int(b[1])
				if h&6 == 0 { // QoS 0: geen berichtnummer, geen bevestiging
					got = append(got, sent{h, string(b[2 : 2+n]), string(b[2+n:])})
					continue
				}
				got = append(got, sent{h, string(b[2 : 2+n]), string(b[4+n:])})
				c.Write([]byte{0x40, 2, b[2+n], b[3+n]})
			}
		}
		out <- got
	}()
	return mqttConfig{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, Topic: "Acomremote", User: "u", pass: "p"}, out
}

func TestSend(t *testing.T) {
	c, out := broker(t, 0)
	if err := mqttSend(c, "turn_on"); err != nil {
		t.Fatal(err)
	}
	g := <-out
	if len(g) != 3 {
		t.Fatalf("%d berichten", len(g))
	}
	if g[1].topic != discoveryTopic || g[1].head != 0x33 || !json.Valid([]byte(g[1].payload)) || !strings.Contains(g[1].payload, `"state_topic":"Acomremote"`) {
		t.Fatalf("detectie: %+v", g[1])
	}
	if g[2] != (sent{0x32, "Acomremote", `{"event_type":"turn_on"}`}) {
		t.Fatalf("gebeurtenis (mag niet retained zijn): %+v", g[2])
	}
}

func TestOnlyDiscovery(t *testing.T) {
	c, out := broker(t, 0)
	if err := mqttSend(c, ""); err != nil {
		t.Fatal(err)
	}
	if g := <-out; len(g) != 2 {
		t.Fatalf("test mag geen druk versturen: %+v", g)
	}
}

func TestRefused(t *testing.T) {
	c, _ := broker(t, 5)
	if err := mqttSend(c, "turn_on"); err == nil || !strings.Contains(err.Error(), "wachtwoord") {
		t.Fatal(err)
	}
}

func TestTelemetry(t *testing.T) {
	c, out := broker(t, 0)
	up := make(chan error, 9)
	tl := startTelemetry(c, func(err error) { up <- err })
	tl.set([]teleMsg{{"a/config", "{}"}, {"Acomremote/telemetry", "1"}})
	if err := <-up; err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	tl.set([]teleMsg{{"Acomremote/telemetry", "2"}})
	time.Sleep(50 * time.Millisecond)
	tl.close()
	g := <-out
	if !strings.Contains(g[0].payload, "Acomremote/status") {
		t.Fatal("geen laatste wil")
	}
	want := []sent{{0x31, "Acomremote/status", "online"}, {0x31, "a/config", "{}"}, {0x31, "Acomremote/telemetry", "1"}, {0x31, "Acomremote/telemetry", "2"}, {0x31, "Acomremote/status", "offline"}}
	if len(g) != len(want)+1 {
		t.Fatalf("%+v", g)
	}
	for i, w := range want {
		if g[i+1] != w {
			t.Fatalf("%d: %+v", i, g[i+1])
		}
	}
}
