package swiftappkit

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/install"
)

// requireAqua skips outside a GUI login session. launchd has no gui/<uid>
// domain over SSH, and setActivationPolicy and WebKit both need a window server.
func requireAqua(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	out, err := exec.Command("launchctl", "managername").Output()
	if err != nil || strings.TrimSpace(string(out)) != "Aqua" {
		t.Skipf("not a GUI login session (%s)", out)
	}
}

// requireScreen skips a test that raises a window and takes focus, unless CI
// or PERCH_WINDOW_TESTS asks for it: on a desk, it lands on whatever the
// person running the suite was doing.
func requireScreen(t *testing.T) {
	t.Helper()
	requireAqua(t)
	if os.Getenv("CI") == "" && os.Getenv("PERCH_WINDOW_TESTS") == "" {
		t.Skip("raises a window; set PERCH_WINDOW_TESTS=1 to run it")
	}
}

// buildWindowProbe compiles a probe with Window.swift beside Runtime.swift, so
// it can drive PerchWebWindow. buildProbe alone omits it: Window.swift is emitted
// only for a spec that declares a window.
func buildWindowProbe(t *testing.T, source string) string {
	t.Helper()
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	files := append(runtimeFiles(),
		backend.File{Name: "Window.swift", Body: windowSwift},
		backend.File{Name: "main.swift", Body: []byte(source)})
	return compileProbe(t, swiftc, files)
}

// TestInstalledAgentStaysDownAfterACleanExit is the regression for KeepAlive.
// Every docs example ends with a Quit item; quitting exits 0, and an
// unconditional KeepAlive brought the widget straight back. This bootstraps the
// plist perch actually writes rather than one written for the test, so the
// assertion is about the shipped template.
func TestInstalledAgentStaysDownAfterACleanExit(t *testing.T) {
	requireAqua(t)

	dir := t.TempDir()
	label := "dev.perch.test.cleanexit." + strconv.Itoa(os.Getpid())
	domain := "gui/" + strconv.Itoa(os.Getuid())
	marker := filepath.Join(dir, "runs")

	// Appends a line and exits 0, the way a widget quit from its own menu does.
	program := filepath.Join(dir, "once.sh")
	script := fmt.Sprintf("#!/bin/sh\necho ran >> %q\nexit 0\n", marker)
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	plist := filepath.Join(dir, label+".plist")
	if err := os.WriteFile(plist, []byte(install.AgentPlist(label, program, install.InstallPATH(), dir)), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = exec.Command("launchctl", "bootout", domain+"/"+label).Run() })
	if out, err := exec.Command("launchctl", "bootstrap", domain, plist).CombinedOutput(); err != nil {
		t.Fatalf("bootstrap: %v\n%s", err, out)
	}

	// RunAtLoad fires once; a restart loop would keep appending.
	time.Sleep(3 * time.Second)
	body, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("the agent never ran: %v", err)
	}
	if runs := strings.Count(string(body), "ran"); runs != 1 {
		t.Errorf("the agent ran %d times after exiting 0; launchd is restarting a clean exit", runs)
	}
}

// dockProbe mirrors what the generated Controller does with onVisibilityChange,
// and reports the activation policy at each step. Getting the order wrong does
// not error — it strands the menu bar or activates an app with no Dock tile.
const dockProbe = `
import AppKit

let app = NSApplication.shared
app.setActivationPolicy(.accessory)

func policy() -> String {
    switch NSApp.activationPolicy() {
    case .regular: return "regular"
    case .accessory: return "accessory"
    default: return "other"
    }
}

let window = PerchWebWindow(
    url: "about:blank", title: "probe", width: 400, height: 300,
    zoom: nil, autosaveName: "ProbeWindow")
window.onVisibilityChange = { visible in
    if visible {
        NSApp.setActivationPolicy(.regular)
    } else {
        NSApp.setActivationPolicy(.accessory)
        NSApp.deactivate()
    }
}

print("launch=\(policy())")
print("presented=\(window.isPresented)")
window.show()
print("open=\(policy())")
print("openPresented=\(window.isPresented)")
window.hide()
print("closed=\(policy())")
print("closedPresented=\(window.isPresented)")
window.show()
print("reopen=\(policy())")

func settle(_ seconds: TimeInterval) {
    let until = Date().addingTimeInterval(seconds)
    while Date() < until { RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05)) }
}
settle(0.5)
NSApp.windows.first { $0.title == "probe" }!.miniaturize(nil)
settle(1.5)
print("minimized=\(window.isPresented)")
window.hide()
print("minimizedClosed=\(policy()) \(window.isPresented)")
window.show()
settle(1)
print("minimizedReopened=\(policy()) \(window.isPresented)")
NSApp.hide(nil)
settle(1)
print("hidden=\(window.isPresented)")
window.hide()
print("hiddenClosed=\(policy()) \(window.isPresented)")

// Close goes to whichever window is under the keyboard, which the About panel
// can be; the dashboard's own answer to it is to hide.
final class Actions: NSObject, PerchWindowActions {
    func closeWindow() {}
    func reloadWindow() {}
    func zoomIn() {}
    func zoomOut() {}
    func actualSize() {}
    func requestQuit() {}
}
let actions = Actions()
PerchMainMenu.install(appName: "probe", canZoom: false, mirror: PerchMenuMirror(nodes: { [] }, repoll: {}), target: actions)
let cmdW = app.mainMenu!.items.compactMap(\.submenu).flatMap(\.items).first { $0.keyEquivalent == "w" }!
print("cmdW=\(cmdW.target == nil) \(NSStringFromSelector(cmdW.action!))")
window.show()
settle(1)
NSApp.windows.first { $0.title == "probe" }!.performClose(nil)
print("performClosed=\(policy()) \(window.isPresented)")
`

func TestDockTileFollowsTheWindow(t *testing.T) {
	requireScreen(t)
	bin := buildWindowProbe(t, dockProbe)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := []string{
		"launch=accessory",
		"presented=false",
		"open=regular",
		"openPresented=true",
		"closed=accessory",
		"closedPresented=false",
		"reopen=regular",
		"minimized=true",
		"minimizedClosed=accessory false",
		"minimizedReopened=regular true",
		"hidden=true",
		"hiddenClosed=accessory false",
		"cmdW=true performClose:",
		"performClosed=accessory false",
	}
	got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d:\n%s", len(got), len(want), out)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i+1, got[i], want[i])
		}
	}
}

// reloadProbe opens, closes and reopens, then reports. What it costs the server
// is the assertion, and it is counted on the Go side. Told to crash, it ends its
// own page's content process while the window is closed. Told to reload, it does
// so once the window is open again.
const reloadProbe = `
import AppKit
import WebKit

let app = NSApplication.shared
app.setActivationPolicy(.accessory)

let url = CommandLine.arguments[1]
let window = PerchWebWindow(
    url: url, title: "probe", width: 400, height: 300,
    zoom: nil, autosaveName: "ReloadProbeWindow")

func settle(_ seconds: TimeInterval) {
    let until = Date().addingTimeInterval(seconds)
    while Date() < until {
        RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05))
    }
}

window.show()
settle(3)
window.hide()
settle(0.5)
if CommandLine.arguments.contains("crash") {
    let page = NSApp.windows.first { $0.title == "probe" }!.contentView as! WKWebView
    // WebKit waits for the page to be visible, which it never is on a machine
    // whose screen is locked.
    page.setValue(false, forKey: "windowOcclusionDetectionEnabled")
    let pid = page.value(forKey: "_webProcessIdentifier") as! pid_t
    guard pid > 0, kill(pid, SIGKILL) == 0 else { fatalError("no process to end") }
    settle(1)
}
window.show()
settle(3)
if CommandLine.arguments.contains("reload") {
    window.reload()
    settle(2)
}
print("done")
`

// TestReopenReloadsOnlyAfterAFailedLoad is the behavior the design doc called
// entangling — the reason embedded web views were out of scope. A page that
// loaded is reopened as it was, keeping scroll position; one that failed is
// fetched again, so a widget held open across a server restart does not show
// an error page forever.
func TestReopenReloadsOnlyAfterAFailedLoad(t *testing.T) {
	requireScreen(t)
	bin := buildWindowProbe(t, reloadProbe)

	dead, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dead.Close()
	html := func(c net.Conn, status, body string) {
		fmt.Fprintf(c, "HTTP/1.1 %s\r\nContent-Type: text/html\r\nCache-Control: no-store\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", status, len(body), body)
	}
	download := func(c net.Conn) {
		fmt.Fprint(c, "HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: 1\r\nConnection: close\r\n\r\nx")
	}
	for _, tc := range []struct {
		name string
		// page answers the nth request for the window's own page, from 1.
		page func(c net.Conn, n int64)
		args []string
		want int64
		// wantLinks is how often the page's link is asked for, where that is
		// what the case is about.
		wantLinks int64
	}{
		{
			name: "a page that loaded is not fetched again",
			// The frame's 404 is not the page's.
			page: func(c net.Conn, _ int64) { html(c, "200 OK", "ok<iframe src=/missing></iframe>") },
			want: 1,
		},
		{
			name: "a page that failed is fetched again",
			// Sent on to a port nobody answers: the navigation fails rather
			// than rendering an error status, and WebKit asks here only once.
			page: func(c net.Conn, _ int64) {
				fmt.Fprintf(c, "HTTP/1.1 302 Found\r\nLocation: http://%s/\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", dead.Addr())
			},
			want: 2,
		},
		{
			name: "an error page is fetched again",
			page: func(c net.Conn, n int64) {
				if n == 1 {
					html(c, "503 Service Unavailable", "starting")
					return
				}
				html(c, "200 OK", "ok")
			},
			want: 2,
		},
		{
			name: "a page whose slow link was canceled is not fetched again",
			page: func(c net.Conn, _ int64) {
				html(c, "200 OK", "<script>onload = () => setTimeout(() => { location.href = '/slow'; setTimeout(() => stop(), 500) }, 500)</script>")
			},
			want: 1,
		},
		{
			name: "a page stopped while it streamed is not fetched again",
			page: func(c net.Conn, _ int64) {
				fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n<p>ok<script>setTimeout(() => stop(), 500)</script>%s", strings.Repeat(" ", 2048))
				time.Sleep(5 * time.Second)
			},
			want: 1,
		},
		{
			name: "a page whose link was a download is not fetched again",
			page: func(c net.Conn, _ int64) {
				html(c, "200 OK", "<script>onload = () => setTimeout(() => { location.href = '/download' }, 500)</script>")
			},
			want: 1,
		},
		{
			name: "a window with nothing in it yet is fetched again",
			page: func(c net.Conn, _ int64) { download(c) },
			want: 2,
		},
		{
			name: "a page whose process died while closed is fetched again",
			page: func(c net.Conn, _ int64) { html(c, "200 OK", "ok") },
			args: []string{"crash"},
			want: 2,
		},
		{
			name: "a page whose link failed goes back to the page itself, past the cache",
			page: func(c net.Conn, _ int64) {
				body := "<script>onload = () => setTimeout(() => { location.href = '/broken' }, 500)</script>"
				fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nCache-Control: max-age=300\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
			},
			want: 2,
		},
		{
			name: "a reload fetches the link the page followed",
			page: func(c net.Conn, _ int64) {
				html(c, "200 OK", "<script>onload = () => setTimeout(() => { location.href = '/linked' }, 500)</script>")
			},
			args:      []string{"reload"},
			want:      1,
			wantLinks: 2,
		},
		{
			name: "a reload with nothing shown fetches the page",
			page: func(c net.Conn, _ int64) { download(c) },
			args: []string{"reload"},
			want: 3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hits, links int64
			ln := serve(t, func(c net.Conn) {
				defer c.Close()
				// Only the document counts: WebKit also asks for
				// /favicon.ico, which is not a reload of the page.
				switch path(c) {
				case "/":
					tc.page(c, atomic.AddInt64(&hits, 1))
				case "/slow":
					atomic.AddInt64(&links, 1)
					time.Sleep(5 * time.Second)
				case "/download":
					atomic.AddInt64(&links, 1)
					download(c)
				case "/linked":
					atomic.AddInt64(&links, 1)
					html(c, "200 OK", "linked")
				case "/broken":
					atomic.AddInt64(&links, 1)
					html(c, "503 Service Unavailable", "broken")
				default:
					html(c, "404 Not Found", "no")
				}
			})
			run(t, bin, append([]string{"http://" + ln.Addr().String() + "/"}, tc.args...)...)
			if got := atomic.LoadInt64(&hits); got != tc.want {
				t.Errorf("the server was asked for the page %d times, want %d", got, tc.want)
			}
			if strings.Contains(tc.name, "link") && atomic.LoadInt64(&links) == 0 {
				t.Error("the page never followed its link")
			}
			if got := atomic.LoadInt64(&links); tc.wantLinks > 0 && got != tc.wantLinks {
				t.Errorf("the server was asked for the link %d times, want %d", got, tc.wantLinks)
			}
		})
	}
}

// newTabProbe has the page open links the way a click does, which
// evaluateJavaScript counts as, after the page tried one of its own.
const newTabProbe = `
import AppKit
import WebKit

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let window = PerchWebWindow(
    url: CommandLine.arguments[1], title: "probe", width: 400, height: 300,
    zoom: nil, autosaveName: "NewTabProbeWindow")
var opened: [String] = []
window.openInBrowser = { opened.append($0.absoluteString) }

func settle(_ seconds: TimeInterval) {
    let until = Date().addingTimeInterval(seconds)
    while Date() < until { RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05)) }
}
window.show()
let page = NSApp.windows.first { $0.title == "probe" }!.contentView as! WKWebView
// A click made while the page is still arriving is lost with the document it was in.
let deadline = Date().addingTimeInterval(30)
while page.isLoading, Date() < deadline { settle(0.05) }
precondition(!page.isLoading, "the page never finished loading")
settle(3)
print("unasked=\(opened)")
for link in ["https://example.com/docs", "mailto:a@example.com", "file:///etc/hosts", "about:blank"] {
    page.evaluateJavaScript("var a = document.createElement('a'); a.target = '_blank'; a.href = '\(link)'; document.body.append(a); a.click()")
    settle(0.5)
}
page.evaluateJavaScript("window.open()")
settle(0.5)
print("opened=\(opened)")
print("stayed=\(page.url?.absoluteString == CommandLine.arguments[1])")
`

func TestALinkForANewTabOpensInTheBrowser(t *testing.T) {
	requireScreen(t)
	bin := buildWindowProbe(t, newTabProbe)
	ln := serve(t, func(c net.Conn) {
		defer c.Close()
		path(c)
		body := "<body><script>onload = () => window.open('https://example.com/popup')</script></body>"
		fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
	})
	out, err := exec.Command(bin, "http://"+ln.Addr().String()+"/").CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := "unasked=[]\nopened=[\"https://example.com/docs\", \"mailto:a@example.com\"]\nstayed=true\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// path reads the request line and returns what was asked for, or "" if nothing
// arrived. A connection opened and dropped without a request is not a fetch.
func path(c net.Conn) string {
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		return ""
	}
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

// serve accepts connections until the test ends, handing each to handle.
func serve(t *testing.T, handle func(net.Conn)) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handle(c)
		}
	}()
	return ln
}

func run(t *testing.T, bin string, args ...string) {
	t.Helper()
	out, err := exec.Command(bin, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "done") {
		t.Fatalf("the probe did not finish:\n%s", out)
	}
}
