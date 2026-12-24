package main

import (
	"bytes"
	"net"
	"sync"
	"time"
)

type teleMsg struct {
	Topic   string `json:"t"`
	Payload string `json:"p"`
}

// telemetry houdt een verbinding open en stuurt berichten retained. Na een onderbreking
// verbindt ze opnieuw en stuurt ze van elk topic de laatste waarde.
type telemetry struct {
	mu     sync.Mutex
	order  []string
	last   map[string]string
	dirty  map[string]bool
	wake   chan struct{}
	stop   chan struct{}
	done   chan struct{}
	notify func(error) // nil: verbonden
}

func startTelemetry(c mqttConfig, notify func(error)) *telemetry {
	t := &telemetry{last: map[string]string{}, dirty: map[string]bool{}, wake: make(chan struct{}, 1),
		stop: make(chan struct{}), done: make(chan struct{}), notify: notify}
	go t.run(c)
	return t
}

func (t *telemetry) set(list []teleMsg) {
	t.mu.Lock()
	for _, m := range list {
		if _, ok := t.last[m.Topic]; !ok {
			t.order = append(t.order, m.Topic)
		}
		t.last[m.Topic] = m.Payload
		t.dirty[m.Topic] = true
	}
	t.mu.Unlock()
	select {
	case t.wake <- struct{}{}:
	default:
	}
}

// pending geeft de gewijzigde berichten, in de volgorde waarin de topics voor het eerst kwamen.
func (t *telemetry) pending() (out []teleMsg) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, topic := range t.order {
		if t.dirty[topic] {
			out = append(out, teleMsg{topic, t.last[topic]})
		}
	}
	clear(t.dirty)
	return
}

func (t *telemetry) close() {
	close(t.stop)
	select {
	case <-t.done:
	case <-time.After(1500 * time.Millisecond):
	}
}

func (t *telemetry) run(c mqttConfig) {
	defer close(t.done)
	wait := 5 * time.Second
	for {
		err := t.session(c, func() { wait = 5 * time.Second; t.notify(nil) })
		if err == nil {
			return
		}
		t.notify(err)
		select {
		case <-t.stop:
			return
		case <-time.After(wait):
		}
		wait = min(2*wait, time.Minute)
	}
}

// session loopt tot stop (nil) of een fout.
func (t *telemetry) session(c mqttConfig, up func()) error {
	status := c.Topic + "/status"
	conn, r, err := mqttDial(c, status)
	if err != nil {
		return err
	}
	defer conn.Close()
	lost := make(chan error, 1)
	go func() { // de broker antwoordt op elke ping, dus stilte betekent een dode verbinding
		for {
			conn.SetReadDeadline(time.Now().Add(45 * time.Second))
			if _, _, err := mqttRead(r); err != nil {
				lost <- err
				return
			}
		}
	}()
	send := func(topic, payload string) error {
		var b bytes.Buffer
		mqttString(&b, topic)
		b.WriteString(payload)
		return t.write(conn, 0x31, b.Bytes())
	}
	t.mu.Lock()
	for topic := range t.last {
		t.dirty[topic] = true
	}
	t.mu.Unlock()
	if err := send(status, "online"); err != nil {
		return err
	}
	up()
	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()
	for {
		for _, m := range t.pending() {
			if err := send(m.Topic, m.Payload); err != nil {
				return err
			}
		}
		select {
		case <-t.wake:
		case <-ping.C:
			if err := t.write(conn, 0xC0, nil); err != nil {
				return err
			}
		case err := <-lost:
			return err
		case <-t.stop:
			send(status, "offline")
			t.write(conn, 0xE0, nil)
			return nil
		}
	}
}

func (t *telemetry) write(conn net.Conn, head byte, body []byte) error {
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return mqttPacket(conn, head, body)
}
