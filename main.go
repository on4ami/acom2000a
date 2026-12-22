//go:build windows

// Acom 2000A Control: bedieningspaneel voor de ACOM 2000A in een eigen Windows-venster.
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed index.html
var page string

//go:embed shim.js
var shim string

const title = "Acom 2000A Control"

var (
	user32        = windows.NewLazySystemDLL("user32.dll")
	setWindowPos  = user32.NewProc("SetWindowPos")
	getWindowRect = user32.NewProc("GetWindowRect")
	getClientRect = user32.NewProc("GetClientRect")
	getDpi        = user32.NewProc("GetDpiForWindow")
	getSysDpi     = user32.NewProc("GetDpiForSystem")
	monitorFrom   = user32.NewProc("MonitorFromWindow")
	monitorInfo   = user32.NewProc("GetMonitorInfoW")
	findWindow    = user32.NewProc("FindWindowW")
	showWindow    = user32.NewProc("ShowWindow")
	foreground    = user32.NewProc("SetForegroundWindow")
)

type rect struct{ L, T, R, B int32 }

func utf(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func message(text string) {
	windows.MessageBox(0, utf(text), utf(title), windows.MB_OK|windows.MB_ICONWARNING)
}

func main() {
	runtime.LockOSThread()
	selftest := flag.String("selftest", "", "schrijf na 6 seconden de toestand naar dit bestand en stop")
	flag.Parse()

	// Een tweede exemplaar zou dezelfde COM-poort willen: toon het eerste.
	if _, err := windows.CreateMutex(nil, false, utf("Acom2000AControl")); err == windows.ERROR_ALREADY_EXISTS {
		if h, _, _ := findWindow.Call(0, uintptr(unsafe.Pointer(utf(title)))); h != 0 {
			showWindow.Call(h, windows.SW_RESTORE)
			foreground.Call(h)
		}
		return
	}

	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "Acom2000AControl")
	os.MkdirAll(dir, 0o755)
	file := filepath.Join(dir, "settings.json")
	settings := "null"
	if b, err := os.ReadFile(file); err == nil && json.Valid(b) {
		s, _ := json.Marshal(string(b))
		settings = string(s)
	}

	scale := 1.0
	if d, _, _ := getSysDpi.Call(); d > 0 {
		scale = float64(d) / 96
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = dir
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(cache, "Acom2000AControl", "WebView2"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: title, Width: uint(700 * scale), Height: uint(900 * scale), IconId: 1,
		},
	})
	if w == nil {
		message("Microsoft Edge WebView2 Runtime ontbreekt.\n\nInstalleer die via https://developer.microsoft.com/microsoft-edge/webview2/ en start het programma opnieuw.")
		os.Exit(1)
	}
	defer w.Destroy()
	hwnd := uintptr(w.Window())
	w.SetSize(int(380*scale), int(320*scale), webview2.HintMin)

	var mu sync.Mutex
	ports := map[int]chan string{}
	var running sync.WaitGroup
	event := func(id int, kind, data string) {
		b, _ := json.Marshal(data)
		i, _ := json.Marshal(id)
		w.Dispatch(func() { w.Eval("__ev(" + string(i) + ",'" + kind + "'," + string(b) + ")") })
	}
	w.Bind("__save", func(s string) {
		if json.Valid([]byte(s)) {
			os.WriteFile(file, []byte(s), 0o644)
		}
	})
	w.Bind("__open", func(id int, name string, baud int, parity string, data, stop int) {
		in := make(chan string, 256)
		mu.Lock()
		ports[id] = in
		mu.Unlock()
		running.Add(1)
		go func() {
			defer running.Done()
			runPort(portConfig{name, parity, baud, data, stop}, in, func(s string) { event(id, "data", s+"\n") })
			mu.Lock()
			delete(ports, id)
			mu.Unlock()
			event(id, "close", "")
		}()
	})
	w.Bind("__write", func(id int, s string) {
		mu.Lock()
		in := ports[id]
		mu.Unlock()
		if in == nil {
			return
		}
		for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
			select {
			case in <- strings.TrimSpace(l):
			default:
			}
		}
	})
	w.Bind("__ontop", func(on bool) {
		after := ^uintptr(1) // HWND_NOTOPMOST
		if on {
			after = ^uintptr(0) // HWND_TOPMOST
		}
		setWindowPos.Call(hwnd, after, 0, 0, 0, 0, 0x0001|0x0002|0x0010)
	})
	w.Bind("__place", func(cw, ch int) {
		var o, c rect
		mi := struct {
			size          uint32
			monitor, work rect
			flags         uint32
		}{size: 40}
		getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&o)))
		getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&c)))
		m, _, _ := monitorFrom.Call(hwnd, 2)
		monitorInfo.Call(m, uintptr(unsafe.Pointer(&mi)))
		a := mi.work
		s := scale
		if d, _, _ := getDpi.Call(hwnd); d > 0 {
			s = float64(d) / 96
		}
		ww := min(int32(float64(cw)*s)+(o.R-o.L)-c.R, a.R-a.L)
		hh := min(int32(float64(ch)*s)+(o.B-o.T)-c.B, a.B-a.T)
		// Binnen het scherm houden waar het venster nu staat.
		x, y := max(a.L, min(o.L, a.R-ww)), max(a.T, min(o.T, a.B-hh))
		setWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(ww), uintptr(hh), 0x0004|0x0010)
	})
	w.Bind("__report", func(s string) {
		os.WriteFile(*selftest, []byte(s), 0o644)
		w.Terminate()
	})
	if *selftest != "" {
		time.AfterFunc(6*time.Second, func() {
			w.Dispatch(func() {
				w.Eval(`__report(JSON.stringify({lcd:document.getElementById('lcd').getAttribute('aria-label'),msg:document.getElementById('msg').textContent,intro:document.getElementById('intro').hidden,w:innerWidth,h:innerHeight}))`)
			})
		})
		time.AfterFunc(40*time.Second, func() { os.Exit(2) })
	}
	w.Init(strings.Replace(shim, "SETTINGS", settings, 1))
	w.SetHtml(page)
	w.Run()

	// Venster gesloten: poorten netjes sluiten, zodat DTR en RTS zeker laag zijn.
	mu.Lock()
	for _, in := range ports {
		select {
		case in <- "C":
		default:
		}
	}
	mu.Unlock()
	done := make(chan struct{})
	go func() { running.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}
