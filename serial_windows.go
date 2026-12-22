//go:build windows

package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type portConfig struct {
	name, parity     string
	baud, data, stop int
}

type serialPort struct{ h windows.Handle }

type stepError struct {
	step string
	code windows.Errno
}

func (e stepError) Error() string {
	return fmt.Sprintf("[%s, code %d] %s", e.step, uint32(e.code), e.code.Error())
}

func fail(step string, err error) error {
	var c windows.Errno
	if errors.As(err, &c) {
		return stepError{step, c}
	}
	return fmt.Errorf("[%s] %w", step, err)
}

const serialMap = `HARDWARE\DEVICEMAP\SERIALCOMM`

// serialPorts geeft per COM-poort de naam van de driver.
func serialPorts() map[string]string {
	out := map[string]string{}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, serialMap, registry.QUERY_VALUE)
	if err != nil {
		return out
	}
	defer k.Close()
	names, _ := k.ReadValueNames(0)
	for _, n := range names {
		if v, _, err := k.GetStringValue(n); err == nil {
			out[v] = n
		}
	}
	return out
}

// openPort opent de poort met DTR en RTS uit. De tweede waarde is een waarschuwing.
func openPort(c portConfig) (*serialPort, string, error) {
	name, err := windows.UTF16PtrFromString(`\\.\` + c.name)
	if err != nil {
		return nil, "", err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, "", fail("openen", err)
	}
	p, note := &serialPort{h}, ""
	var d windows.DCB
	size := uint32(unsafe.Sizeof(d))
	d.DCBlength = size
	if windows.GetCommState(h, &d) != nil {
		d = windows.DCB{DCBlength: size, XonLim: 2048, XoffLim: 512, XonChar: 17, XoffChar: 19}
	}
	old, flags := d.Flags, uint32(1) // fBinary, DTR en RTS uit, geen handshake
	d.BaudRate, d.ByteSize, d.StopBits = uint32(c.baud), byte(c.data), 0
	if c.stop == 2 {
		d.StopBits = 2
	}
	d.Parity = map[string]byte{"N": 0, "O": 1, "E": 2}[c.parity]
	if d.Parity != 0 {
		flags |= 2
	}
	d.Flags = flags
	if windows.SetCommState(h, &d) != nil {
		d.Flags = flags | old&0x3030
		if err := windows.SetCommState(h, &d); err != nil {
			note = "De driver weigert de poortinstellingen: " + err.Error()
		}
	}
	// Lezen keert meteen terug, schrijven wacht hoogstens 2 seconden.
	t := windows.CommTimeouts{ReadIntervalTimeout: 0xFFFFFFFF, WriteTotalTimeoutConstant: 2000}
	if err := windows.SetCommTimeouts(h, &t); err != nil {
		windows.CloseHandle(h)
		return nil, "", fail("time-outs instellen", err)
	}
	p.lines(false)
	return p, note, nil
}

func (p *serialPort) lines(on bool) error {
	dtr, rts := uint32(windows.CLRDTR), uint32(windows.CLRRTS)
	if on {
		dtr, rts = windows.SETDTR, windows.SETRTS
	}
	return errors.Join(windows.EscapeCommFunction(p.h, dtr), windows.EscapeCommFunction(p.h, rts))
}

func (p *serialPort) write(b byte) error {
	var n uint32
	if err := windows.WriteFile(p.h, []byte{b}, &n, nil); err != nil {
		return fail("schrijven", err)
	}
	if n != 1 {
		return errors.New("[schrijven] time-out")
	}
	return nil
}

func (p *serialPort) close() {
	p.lines(false)
	windows.CloseHandle(p.h)
}

// runPort bedient een poort tot "C" of een fout. Regels naar het paneel:
// L poorten, O open, R ontvangen (hex), P puls, N opmerking, D driver, X fout.
func runPort(c portConfig, in <-chan string, say func(string)) {
	ports := serialPorts()
	var names []string
	for n := range ports {
		names = append(names, n)
	}
	sort.Strings(names)
	say("L " + strings.Join(names, ","))
	if c.name == "LIST" {
		return
	}
	stop := func(err error) {
		kind := "Fout"
		var s stepError
		if errors.As(err, &s) && s.step == "openen" {
			switch s.code {
			case windows.ERROR_FILE_NOT_FOUND:
				kind = "FileNotFound"
			case windows.ERROR_ACCESS_DENIED:
				kind = "UnauthorizedAccess"
			}
		}
		if d, ok := ports[c.name]; ok {
			say("D driver " + d)
		}
		say("X " + kind + " " + strings.Join(strings.Fields(err.Error()), " "))
	}
	p, note, err := openPort(c)
	for try := 0; try < 2 && errors.Is(err, windows.ERROR_GEN_FAILURE); try++ {
		say("N Openen mislukt, nieuwe poging: " + err.Error())
		time.Sleep(400 * time.Millisecond)
		p, note, err = openPort(c)
	}
	if err != nil {
		stop(err)
		return
	}
	defer p.close()
	if note != "" {
		say("N " + note)
	}
	say("O " + c.name)
	buf := make([]byte, 512)
	var pulseEnd time.Time
	for {
		var n uint32
		if err := windows.ReadFile(p.h, buf, &n, nil); err != nil {
			stop(fail("lezen", err))
			return
		}
		if n > 0 {
			say("R " + hex.EncodeToString(buf[:n]))
		}
		select {
		case line := <-in:
			switch {
			case line == "C":
				return
			case strings.HasPrefix(line, "W "):
				data, _ := hex.DecodeString(line[2:])
				for _, b := range data {
					if err := p.write(b); err != nil {
						stop(err)
						return
					}
					time.Sleep(15 * time.Millisecond)
				}
			case strings.HasPrefix(line, "P "):
				sec, _ := strconv.Atoi(line[2:])
				if err := p.lines(true); err != nil {
					say("N DTR/RTS wordt door deze poort niet ondersteund.")
				}
				pulseEnd = time.Now().Add(time.Duration(min(max(sec, 1), 10)) * time.Second)
				say("P 1")
			}
		default:
		}
		if !pulseEnd.IsZero() && time.Now().After(pulseEnd) {
			p.lines(false)
			pulseEnd = time.Time{}
			say("P 0")
		}
		time.Sleep(15 * time.Millisecond)
	}
}
