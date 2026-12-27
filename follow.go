package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
)

// follower luistert naar de frequentie van de radio, zoals een OmniRig-brug die via MQTT publiceert.
// Hij gebruikt een eigen verbinding, zodat hij ook zonder telemetrie werkt.
type follower struct {
	stop chan struct{}
	on   func(name, value string)
	up   func(error) // nil: verbonden
}

// followTopics zijn de topics onder het basistopic van de radio.
var followTopics = []string{"vfoa/frequency", "vfob/frequency", "tx_vfo", "status"}

func startFollower(c mqttConfig, base string, on func(name, value string), up func(error)) *follower {
	f := &follower{make(chan struct{}), on, up}
	go f.run(c, base)
	return f
}

func (f *follower) close() { close(f.stop) }

func (f *follower) run(c mqttConfig, base string) {
	wait := 5 * time.Second
	for {
		err := f.session(c, base, func() { wait = 5 * time.Second; f.up(nil) })
		if err == nil {
			return
		}
		select {
		case <-f.stop:
			return
		default:
		}
		f.up(err)
		select {
		case <-f.stop:
			return
		case <-time.After(wait):
		}
		wait = min(2*wait, time.Minute)
	}
}

func subscribe(w interface{ Write([]byte) (int, error) }, topics []string) error {
	var b bytes.Buffer
	binary.Write(&b, binary.BigEndian, uint16(1))
	for _, t := range topics {
		mqttString(&b, t)
		b.WriteByte(0) // QoS 0
	}
	return mqttPacket(w, 0x82, b.Bytes())
}

// session loopt tot close (nil) of een fout.
func (f *follower) session(c mqttConfig, base string, ready func()) error {
	base = strings.Trim(strings.TrimSpace(base), "/")
	if base == "" || strings.ContainsAny(base, "+#\x00") {
		return errors.New("vul een geldig topic van de radio in")
	}
	conn, r, err := mqttDial(c, "")
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Time{})
	var list []string
	for _, t := range followTopics {
		list = append(list, base+"/"+t)
	}
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := subscribe(conn, list); err != nil {
		return err
	}
	lost := make(chan error, 1)
	go func() {
		lost <- f.read(r, func() { conn.SetReadDeadline(time.Now().Add(45 * time.Second)) }, base+"/", ready)
	}()
	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ping.C:
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := mqttPacket(conn, 0xC0, nil); err != nil {
				return err
			}
		case err := <-lost:
			return err
		case <-f.stop:
			mqttPacket(conn, 0xE0, nil)
			return nil
		}
	}
}

func (f *follower) read(r *bufio.Reader, extend func(), prefix string, ready func()) error {
	for {
		extend()
		head, b, err := mqttRead(r)
		if err != nil {
			return err
		}
		switch head & 0xF0 {
		case 0x90:
			for _, code := range b[min(2, len(b)):] {
				if code == 0x80 {
					return fmt.Errorf("de broker weigert het topic %s", strings.TrimSuffix(prefix, "/"))
				}
			}
			ready()
		case 0x30:
			if len(b) < 2 {
				continue
			}
			n := 2 + int(binary.BigEndian.Uint16(b))
			if n > len(b) {
				continue
			}
			p := b[n:]
			if head&6 != 0 && len(p) >= 2 {
				p = p[2:]
			}
			if name, ok := strings.CutPrefix(string(b[2:n]), prefix); ok && len(p) <= 64 {
				select {
				case <-f.stop:
					return nil
				default:
					f.on(name, string(p))
				}
			}
		}
	}
}
