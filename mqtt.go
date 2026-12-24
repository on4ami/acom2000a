package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type mqttConfig struct {
	Host  string `json:"host"`
	Port  int    `json:"port"`
	TLS   bool   `json:"tls"`
	User  string `json:"user"`
	Topic string `json:"topic"`
	pass  string
}

// discoveryTopic laat Home Assistant de knop automatisch vinden.
const discoveryTopic = "homeassistant/event/acom2000a/onoff/config"

func discoveryPayload(topic string) []byte {
	b, _ := json.Marshal(map[string]any{
		"name":         "Aan-uitknop",
		"unique_id":    "acom2000a_onoff",
		"state_topic":  topic,
		"event_types":  []string{"turn_on", "turn_off"},
		"device_class": "button",
		"icon":         "mdi:power",
		"qos":          1,
		"device":       map[string]any{"identifiers": []string{"acom2000a"}, "name": "ACOM 2000A", "manufacturer": "ACOM", "model": "2000A"},
		"origin":       map[string]any{"name": "Acom 2000A Control", "support_url": "https://github.com/on4ami/acom2000a"},
	})
	return b
}

func mqttString(b *bytes.Buffer, s string) {
	binary.Write(b, binary.BigEndian, uint16(len(s)))
	b.WriteString(s)
}

func mqttPacket(w io.Writer, head byte, body []byte) error {
	p, n := []byte{head}, len(body)
	for {
		d := byte(n % 128)
		if n /= 128; n > 0 {
			d |= 128
		}
		p = append(p, d)
		if n == 0 {
			break
		}
	}
	_, err := w.Write(append(p, body...))
	return err
}

func mqttRead(r *bufio.Reader) (byte, []byte, error) {
	head, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	n, err := binary.ReadUvarint(r) // zelfde codering als de lengte in MQTT
	if err != nil || n > 1<<16 {
		return 0, nil, errors.New("onverwacht antwoord van de broker")
	}
	body := make([]byte, n)
	_, err = io.ReadFull(r, body)
	return head, body, err
}

// mqttDial verbindt en meldt aan. Met will meldt de broker zelf "offline" als het programma wegvalt.
func mqttDial(c mqttConfig, will string) (net.Conn, *bufio.Reader, error) {
	if c.Host == "" || c.Topic == "" || strings.ContainsAny(c.Topic, "+#\x00") {
		return nil, nil, errors.New("vul een broker en een geldig topic in")
	}
	d := &net.Dialer{Timeout: 5 * time.Second}
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	var conn net.Conn
	var err error
	if c.TLS {
		conn, err = tls.DialWithDialer(d, "tcp", addr, &tls.Config{ServerName: c.Host})
	} else {
		conn, err = d.Dial("tcp", addr)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("geen verbinding met %s: %w", addr, err)
	}
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	r := bufio.NewReader(conn)
	if err := mqttLogin(conn, r, c, will); err != nil {
		conn.Close()
		return nil, nil, err
	}
	return conn, r, nil
}

func mqttLogin(conn net.Conn, r *bufio.Reader, c mqttConfig, will string) error {
	id := make([]byte, 6)
	rand.Read(id)
	flags := byte(2) // schone sessie
	if will != "" {
		flags |= 0x24 // laatste wil, retained
	}
	if c.User != "" {
		flags |= 0x80
		if c.pass != "" {
			flags |= 0x40
		}
	}
	var b bytes.Buffer
	mqttString(&b, "MQTT")
	b.Write([]byte{4, flags, 0, 30})
	mqttString(&b, "acom2000a-"+hex.EncodeToString(id))
	if will != "" {
		mqttString(&b, will)
		mqttString(&b, "offline")
	}
	if c.User != "" {
		mqttString(&b, c.User)
		if c.pass != "" {
			mqttString(&b, c.pass)
		}
	}
	if err := mqttPacket(conn, 0x10, b.Bytes()); err != nil {
		return err
	}
	head, body, err := mqttRead(r)
	if err != nil {
		return fmt.Errorf("de broker antwoordt niet: %w", err)
	}
	if head != 0x20 || len(body) != 2 {
		return errors.New("onverwacht antwoord van de broker")
	}
	switch body[1] {
	case 0:
		return nil
	case 4, 5:
		return errors.New("de broker weigert de gebruikersnaam of het wachtwoord")
	}
	return fmt.Errorf("de broker weigert de verbinding (code %d)", body[1])
}

// mqttSend verbindt, vernieuwt de detectie voor Home Assistant en stuurt de gebeurtenis.
// Een lege gebeurtenis test alleen de verbinding. MQTT 3.1.1, QoS 1. De gebeurtenis wordt
// nooit bewaard (retain): anders zou een herstart van Home Assistant de knop opnieuw indrukken.
func mqttSend(c mqttConfig, event string) error {
	conn, r, err := mqttDial(c, "")
	if err != nil {
		return err
	}
	defer conn.Close()
	publish := func(n uint16, topic string, payload []byte, retain byte) error {
		var b bytes.Buffer
		mqttString(&b, topic)
		binary.Write(&b, binary.BigEndian, n)
		b.Write(payload)
		if err := mqttPacket(conn, 0x32|retain, b.Bytes()); err != nil {
			return err
		}
		head, body, err := mqttRead(r)
		if err != nil {
			return fmt.Errorf("geen bevestiging van de broker: %w", err)
		}
		if head != 0x40 || len(body) != 2 || binary.BigEndian.Uint16(body) != n {
			return errors.New("onverwacht antwoord van de broker")
		}
		return nil
	}
	if err := publish(1, discoveryTopic, discoveryPayload(c.Topic), 1); err != nil {
		return err
	}
	if event != "" {
		p, _ := json.Marshal(map[string]string{"event_type": event})
		if err := publish(2, c.Topic, p, 0); err != nil {
			return err
		}
	}
	return mqttPacket(conn, 0xE0, nil)
}
