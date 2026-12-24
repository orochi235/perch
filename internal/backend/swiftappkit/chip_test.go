package swiftappkit

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/backend"
)

const chipProbe = `
import AppKit

let button = NSStatusBarButton(frame: .zero)
func layout(_ tint: Tint?, badge: String, open: Bool) -> String {
    StatusButton.paint(MenuIcon.symbol("tray.full").image(), tint: tint, badge: badge, dim: false, menuOpen: open, on: button)
    return "image \(button.image?.size ?? .zero) title \"\(button.title)\" width \(button.intrinsicContentSize.width)"
}
for style in [Tint.Style.dot, .glyph, .accent, .chip] {
    for wrap in [Tint.Wrap.icon, .all] {
        for badge in ["", "12"] {
            let tint = Tint(color: "teal", alpha: style == .chip ? Tint.chipAlpha : 1, style: style,
                            size: .small, corner: .bottomRight, wrap: wrap)
            print("\(style) wrap:\(wrap) badge:\"\(badge)\"|\(layout(tint, badge: badge, open: false))|\(layout(tint, badge: badge, open: true))")
        }
    }
}
`

// Opening the menu must not move or resize the status item, whatever the tint
// and wherever its count sits: a chip's patch turns clear rather than going.
func TestStatusItemKeepsItsLayoutWhileTheMenuIsOpen(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, chipProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 16 {
		t.Fatalf("probe printed %d cases, want 16:\n%s", len(lines), out)
	}
	for _, line := range lines {
		c := strings.Split(line, "|")
		if len(c) != 3 {
			t.Fatalf("probe line %q", line)
		}
		if c[1] != c[2] {
			t.Errorf("%s: closed %s\n\topen   %s", c[0], c[1], c[2])
		}
	}
}

const linesProbe = `
import AppKit

let button = NSStatusBarButton(frame: .zero)
func shown(_ badge: String, _ wrap: Tint.Wrap, _ icon: NSImage) -> String {
    let tint = Tint(color: "teal", alpha: 1, style: .chip, size: .small, corner: .bottomRight, wrap: wrap)
    StatusButton.paint(icon, tint: tint, badge: badge, dim: false, menuOpen: false, on: button)
    return "\(button.image!.size) \(button.title)"
}
let icon = MenuIcon.symbol("tray.full").image()!
for wrap in [Tint.Wrap.icon, .all] {
    print(wrap, ["3\n4", "3 \r\n\n  4", "3 4\n"].allSatisfy { shown($0, wrap, icon) == shown("3 4", wrap, icon) })
}
let line = NSAttributedString(string: "4", attributes: [.font: NSFont.menuBarFont(ofSize: 0)]).size().height
_ = shown("4", .all, NSImage(size: NSSize(width: 6, height: 4), flipped: false) { _ in true })
print("holds a line", button.image!.size.height >= line)
`

// A watch can print its count over two lines, and the bar has room for one.
func TestABadgeIsOneLine(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, linesProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	if got, want := string(out), "icon true\nall true\nholds a line true\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const spokenProbe = `
import AppKit

let button = NSStatusBarButton(frame: .zero)
let icon = NSImage(systemSymbolName: "tray.full", accessibilityDescription: "Inbox")!
for (style, wrap) in [(Tint.Style.dot, Tint.Wrap.icon), (.glyph, .icon), (.accent, .icon), (.chip, .icon), (.chip, .all)] {
    for badge in ["", "4"] {
        StatusButton.paint(icon, tint: Tint(color: "teal", alpha: 1, style: style, size: .small, corner: .bottomRight, wrap: wrap),
                           badge: badge, dim: false, menuOpen: false, on: button)
        print(style, wrap, "[\(button.accessibilityLabel() ?? "")] [\(button.accessibilityTitle() ?? "")]")
    }
}
print("the app's own", icon.accessibilityDescription!)
`

// A count drawn into the chip is still a count to VoiceOver, said once, and
// every style keeps what the icon is called.
func TestATintedIconStillSaysWhatItShows(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, spokenProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	want := ""
	for _, style := range []string{"dot", "glyph", "accent", "chip"} {
		want += style + " icon [Inbox] []\n" + style + " icon [Inbox] [ 4]\n"
	}
	want += "chip all [Inbox] []\nchip all [Inbox, 4] []\nthe app's own Inbox\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const displayProbe = `
import AppKit

let menu = NSMenu()
var draws: [Bool] = []
let observers = StatusButton.follow({ menu }) { draws.append($0) }
let center = NSWorkspace.shared.notificationCenter
let moved = Notification.Name("NSWorkspaceActiveDisplayDidChangeNotification")
center.post(name: moved, object: nil)
NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: menu)
center.post(name: moved, object: nil)
observers.forEach { $0.remove() }
center.post(name: moved, object: nil)
print(draws)
`

// Focus can move to a window of the same app on another display, whose menu
// bar becomes the active one with no app activating.
func TestTheStatusItemRedrawsAsTheActiveDisplayChanges(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, displayProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	if got, want := string(out), "[false, true, true]\n"; got != want {
		t.Errorf("redraws: got %s, want %s", got, want)
	}
}

const inkProbe = `
import AppKit

func ink(_ color: String, _ alpha: CGFloat, open: Bool = false) -> String {
    let ink = Tint(color: color, alpha: alpha, style: .chip, size: .small, corner: .bottomRight).shown(menuOpen: open).ink
    return ink == .white ? "white" : ink == .black ? "black" : "label"
}
print(ink("#a50a22", 0.85), ink("#ffe066", 0.85), ink("#a50a22", 0.35), ink("#a50a22", 0.85, open: true))
`

// A chip that hides the bar can't use the bar's text color: dark red at 85%
// under a light bar's black icon is unreadable.
func TestAStrongChipInksForItsOwnColor(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, inkProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	if got, want := strings.TrimSpace(string(out)), "white black label label"; got != want {
		t.Errorf("ink: got %q, want %q", got, want)
	}
}

const contrastProbe = `
import AppKit

for color in ["#888888", "#909090", "#707070", "#a50a22", "#116C80", "#ffe066"] {
    print(color, Tint.ink(on: Tint.base(color)!) == .white ? "white" : "black")
}
`

// White or black, whichever has the higher contrast: a brightness cutoff put
// white on mid grays that black reads better on. The site's half of this table
// is the test of the same name in internal/site/figure.
func TestInkIsWhateverContrastsMore(t *testing.T) {
	out, err := exec.Command(buildProbe(t, contrastProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	want := "#888888 black\n#909090 black\n#707070 white\n#a50a22 white\n#116C80 white\n#ffe066 black\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const hexProbe = `
import AppKit

UserDefaults.standard.setVolatileDomain(["tint": "#+12345"], forName: UserDefaults.argumentDomain)
print("tint", Prefs.tint(or: "teal"))
UserDefaults.standard.setVolatileDomain(["tint": "#012345"], forName: UserDefaults.argumentDomain)
print("tint", Prefs.tint(or: "teal"))
print("template", MenuIcon.colored("tray", fg: "", bg: "#+12345").menuImage()!.isTemplate)
print("split", Tint.split("#123456+5"), Tint.split("#12345680"))
`

// Whoever runs the app types its tint, and a poll gives a menu icon's colors:
// what is not #rrggbb is ignored, a sign among the digits included.
func TestASignIsNotAHexDigit(t *testing.T) {
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	files := append(runtimeFiles(),
		backend.File{Name: "StatusItem.swift", Body: statusItemSwift(t)},
		backend.File{Name: "main.swift", Body: []byte(hexProbe)})
	out, err := exec.Command(compileProbe(t, swiftc, files)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	want := "tint teal\ntint #012345\ntemplate true\n" +
		`split ("#123456+5", nil) ("#123456", Optional(0.5019607843137255))` + "\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const dotProbe = `
import AppKit

func art(_ width: CGFloat, _ height: CGFloat) -> NSImage {
    NSImage(size: NSSize(width: width, height: height), flipped: false) { rect in
        NSColor(srgbRed: 0, green: 0, blue: 1, alpha: 1).setFill()
        rect.fill()
        return true
    }
}
func dotted(_ icon: NSImage, _ corner: Tint.Corner, _ alpha: CGFloat) -> NSImage {
    Tint(color: "#ff0000", alpha: alpha, style: .dot, size: .large, corner: corner).apply(to: icon)
}
/// What is drawn at a point, measured from the bottom left.
func at(_ image: NSImage, _ x: CGFloat, _ y: CGFloat) -> String {
    let rep = NSBitmapImageRep(data: image.tiffRepresentation!)!
    let scale = CGFloat(rep.pixelsWide) / image.size.width
    let c = rep.colorAt(x: Int(x * scale), y: rep.pixelsHigh - 1 - Int(y * scale))!
    return c.alphaComponent < 0.5 ? "clear" : c.redComponent > 0.5 ? "dot" : "icon"
}

let wide = art(20, 20)
for alpha in [0, 0.6] as [CGFloat] {
    let image = dotted(wide, .bottomRight, alpha)
    print("\(alpha) \(image.size) template \(image.isTemplate) corner \(at(image, 17, 3)) gap \(at(image, 13.3, 3))")
}
let narrow = art(4, 16)
for corner in [Tint.Corner.bottomLeft, .topRight] {
    let image = dotted(narrow, corner, 1), y: CGFloat = corner == .topRight ? 13 : 3
    print("\(corner) \(image.size) edges \(at(image, 0.6, y)) \(at(image, 5.4, y)) far \(at(image, 3, 16 - y)) beside \(at(image, 0.5, 16 - y))")
}
print("clear \(dotted(narrow, .bottomLeft, 0).size)")
`

// A dot whose opacity an expression takes to 0 leaves the icon whole without
// moving it, and artwork narrower than the dot does not cut the dot off.
func TestADotFitsItsIconAndLeavesNoHole(t *testing.T) {
	out, err := exec.Command(buildProbe(t, dotProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	want := `0.0 (20.0, 20.0) template false corner icon gap icon
0.6 (20.0, 20.0) template false corner dot gap clear
bottomLeft (6.0, 16.0) edges dot dot far icon beside clear
topRight (6.0, 16.0) edges dot dot far icon beside clear
clear (6.0, 16.0)
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const darkArtworkProbe = `
import AppKit

/// The variant a view shows when its own appearance, not the app's, is this.
func drawn(_ image: NSImage, in name: NSAppearance.Name) -> String {
    let view = NSImageView(frame: NSRect(x: 0, y: 0, width: 32, height: 16))
    view.appearance = NSAppearance(named: name)
    view.image = image
    let rep = view.bitmapImageRepForCachingDisplay(in: view.bounds)!
    view.cacheDisplay(in: view.bounds, to: rep)
    let c = rep.colorAt(x: rep.pixelsWide / 2, y: rep.pixelsHigh / 2)!
    return c.alphaComponent < 0.5 ? "nothing" : c.blueComponent > c.redComponent ? "dark" : "light"
}
let dot = Tint(color: "teal", alpha: 1, style: .dot, size: .small, corner: .bottomRight)
let glyph = Tint(color: "teal", alpha: 1, style: .glyph, size: .small, corner: .bottomRight)
func chip(_ color: String, _ alpha: CGFloat) -> Tint {
    Tint(color: color, alpha: alpha, style: .chip, size: .small, corner: .bottomRight)
}
for name in ["both", "one"] {
    let image = MenuIcon.asset(name).menuImage()!
    print("\(name) \(image.size) template \(image.isTemplate)")
    // The same image each time: one drawing must not settle the next.
    for (what, image) in [("plain", image), ("dot", dot.apply(to: image)), ("glyph", glyph.apply(to: image))] {
        print(what, drawn(image, in: .aqua), drawn(image, in: .darkAqua), drawn(image, in: .aqua))
    }
    // A patch that hides the bar is what the artwork is on, until the menu opens.
    for (what, tint) in [("black", chip("#000000", 1)), ("white", chip("#ffffff", 1)), ("faint", chip("#000000", 0.3)),
                         ("open", chip("#000000", 1).shown(menuOpen: true))] {
        let image = tint.apply(to: image)
        print(what, "chip", drawn(image, in: .aqua), drawn(image, in: .darkAqua), drawn(image, in: .aqua))
    }
}
`

// A strongly tinted menu, or a menu bar over a dark desktop, is dark in a light
// app, so the ~dark artwork goes by what it is drawn on.
func TestDarkArtworkFollowsWhatItIsDrawnOn(t *testing.T) {
	requireAqua(t)
	bin := buildProbe(t, darkArtworkProbe)
	red, blue := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	for name, c := range map[string]color.RGBA{"both": red, "both~dark": blue, "one": red} {
		img := image.NewRGBA(image.Rect(0, 0, 40, 20))
		draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
		var body bytes.Buffer
		if err := png.Encode(&body, img); err != nil {
			t.Fatal(err)
		}
		// A bare binary's bundle is the directory it sits in.
		if err := os.WriteFile(filepath.Join(filepath.Dir(bin), name+".png"), body.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	want := `both (32.0, 16.0) template false
plain light dark light
dot light dark light
glyph light dark light
black chip dark dark dark
white chip light light light
faint chip light dark light
open chip light dark light
one (32.0, 16.0) template false
plain light light light
dot light light light
glyph light light light
black chip light light light
white chip light light light
faint chip light light light
open chip light light light
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const patchInkProbe = `
import AppKit

/// The ink drawn on a patch, or WRONG where the other would contrast more with
/// the patch, or where the patch is not this appearance's shade of the color.
func reads(_ image: NSImage, on color: String, in name: NSAppearance.Name) -> String {
    let view = NSImageView(frame: NSRect(origin: .zero, size: image.size))
    view.appearance = NSAppearance(named: name)
    view.image = image
    let rep = view.bitmapImageRepForCachingDisplay(in: view.bounds)!
    view.cacheDisplay(in: view.bounds, to: rep)
    func luminance(_ c: NSColor) -> CGFloat {
        let s = c.usingColorSpace(.sRGB)!
        func l(_ v: CGFloat) -> CGFloat { v <= 0.04045 ? v / 12.92 : pow((v + 0.055) / 1.055, 2.4) }
        return 0.2126 * l(s.redComponent) + 0.7152 * l(s.greenComponent) + 0.0722 * l(s.blueComponent)
    }
    let patch = luminance(rep.colorAt(x: 3, y: rep.pixelsHigh / 2)!)
    var shade: CGFloat = 0
    view.appearance!.performAsCurrentDrawingAppearance { shade = luminance(Tint.base(color)!) }
    guard abs(patch - shade) < 0.02 else { return "WRONG" }
    var far = patch
    for x in 0..<rep.pixelsWide {
        for y in 0..<rep.pixelsHigh {
            guard let c = rep.colorAt(x: x, y: y), c.alphaComponent > 0.99 else { continue }
            if abs(luminance(c) - patch) > abs(far - patch) { far = luminance(c) }
        }
    }
    let white = 1.05 / (patch + 0.05) > (patch + 0.05) / 0.05
    return (far > patch) == white ? (white ? "white" : "black") : "WRONG"
}
let font = NSFont.menuFont(ofSize: 0)
var inks: [String: Set<String>] = [:]
for color in ["red", "orange", "yellow", "green", "mint", "teal", "cyan", "blue", "indigo", "purple", "pink", "brown", "gray"] {
    let chip = Tint(color: color, alpha: 1, style: .chip, size: .small, corner: .bottomRight, wrap: .all)
    for (what, image) in [
        ("icon", MenuIcon.colored("square.fill", fg: "", bg: color).menuImage()!),
        ("chip", chip.apply(to: MenuIcon.symbol("square.fill").image()!, badge: "8")),
        ("pill", Badges.pill(MenuBadge(text: "8", symbol: "square.fill", bg: color), font: font)),
    ] {
        // The same image each time: one drawing must not settle the next.
        let got = [NSAppearance.Name.aqua, .darkAqua, .aqua].map { reads(image, on: color, in: $0) }
        if got.contains("WRONG") { print(color, what, got) }
        inks[color, default: []].formUnion(got)
    }
}
print("some color changes ink", inks.values.contains { $0.count == 2 })
`

// A system color is another shade in a dark menu than in a light one, and its
// ink is the one that reads on the shade drawn.
func TestASystemColorsInkFollowsTheShadeDrawn(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, patchInkProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	if got, want := string(out), "some color changes ink true\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const maskProbe = `
import AppKit

/// What is drawn in the middle of an image, and over the whole of its left edge.
func drawn(_ image: NSImage, in name: NSAppearance.Name) -> String {
    let view = NSImageView(frame: NSRect(origin: .zero, size: image.size))
    view.appearance = NSAppearance(named: name)
    view.image = image
    let rep = view.bitmapImageRepForCachingDisplay(in: view.bounds)!
    view.cacheDisplay(in: view.bounds, to: rep)
    func at(_ x: Int) -> String {
        let c = rep.colorAt(x: x, y: rep.pixelsHigh / 2)!.usingColorSpace(.sRGB)!
        return c.alphaComponent < 0.5 ? "clear" : c.redComponent > 0.8 ? "white" : c.redComponent < 0.2 ? "black" : "other"
    }
    return "\(at(rep.pixelsWide / 2)) on \(at(2))"
}
// A black square in a clear margin, as a custom template icon is.
let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: 32, pixelsHigh: 32, bitsPerSample: 8, samplesPerPixel: 4,
                           hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
NSGraphicsContext.saveGraphicsState()
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
NSColor.black.setFill()
NSRect(x: 8, y: 8, width: 16, height: 16).fill()
NSGraphicsContext.restoreGraphicsState()
let mask = NSImage(size: NSSize(width: 16, height: 16))
mask.addRepresentation(rep)
mask.isTemplate = true
for (style, color, alpha) in [(Tint.Style.dot, "teal", 1), (.chip, "#202020", 1), (.chip, "#ffe066", 1), (.chip, "#202020", 0)] as [(Tint.Style, String, CGFloat)] {
    let image = Tint(color: color, alpha: alpha, style: style, size: .small, corner: .topRight).apply(to: mask)
    print(style, color, alpha, drawn(image, in: .aqua), "/", drawn(image, in: .darkAqua))
}
for style in [Tint.Style.glyph, .accent] {
    print(style, Tint(color: "teal", alpha: 1, style: style, size: .small, corner: .topRight).apply(to: mask).isTemplate)
}
print("template still", mask.isTemplate)
`

// A PerchKit app's icon can be a template of its own, which has no symbol layers
// to color: its strokes still read on what they are drawn on, and where a style
// cannot color it, macOS goes on tinting it.
func TestATemplateMaskTakesTheInkASymbolWould(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, maskProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	want := `dot teal 1.0 black on clear / white on clear
chip #202020 1.0 white on black / white on black
chip #ffe066 1.0 black on white / black on white
chip #202020 0.0 black on clear / white on clear
glyph true
accent true
template still true
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const faintGlyphProbe = `
import AppKit

/// The strongest red and the strongest alpha anywhere in an image.
func strongest(_ image: NSImage, in name: NSAppearance.Name) -> (red: CGFloat, alpha: CGFloat) {
    let view = NSImageView(frame: NSRect(origin: .zero, size: image.size))
    view.appearance = NSAppearance(named: name)
    view.image = image
    let rep = view.bitmapImageRepForCachingDisplay(in: view.bounds)!
    view.cacheDisplay(in: view.bounds, to: rep)
    var red: CGFloat = 0, alpha: CGFloat = 0
    for x in 0..<rep.pixelsWide {
        for y in 0..<rep.pixelsHigh {
            guard let c = rep.colorAt(x: x, y: y)?.usingColorSpace(.sRGB) else { continue }
            alpha = max(alpha, c.alphaComponent)
            if c.alphaComponent > 0.4 { red = max(red, c.redComponent - c.blueComponent) }
        }
    }
    return (red, alpha)
}
let plain = MenuIcon.symbol("externaldrive.badge.xmark").image()!
for style in [Tint.Style.glyph, .accent] {
    for name in [NSAppearance.Name.aqua, .darkAqua] {
        let drawn = [0, 0.5, 0.99, 1].map { alpha in
            strongest(Tint(color: "#ff0000", alpha: alpha, style: style, size: .small, corner: .topRight).apply(to: plain), in: name)
        }
        print(style, "visible", drawn.allSatisfy { $0.alpha > 0.8 },
              "red at 0", drawn[0].red > 0.05, "more at 0.5", drawn[1].red > 0.3, "and at 1", drawn[3].red > drawn[1].red + 0.2,
              "no jump", abs(drawn[3].red - drawn[2].red) < 0.05)
    }
}
`

// Opacity says how strong the color is, and an expression can take it to 0: the
// icon goes back to the bar's text color rather than going away.
func TestAFaintGlyphStaysVisible(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, faintGlyphProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	line := " visible true red at 0 false more at 0.5 true and at 1 true no jump true\n"
	if got, want := string(out), strings.Repeat("glyph"+line, 2)+strings.Repeat("accent"+line, 2); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const menuInkProbe = `
import AppKit

func look(_ color: String, _ alpha: CGFloat, menu: Bool = true) -> String {
    let tint = Tint(color: color, alpha: alpha, style: .chip, size: .small, corner: .bottomRight, menu: menu)
    return MenuGlass.appearance(for: tint, over: NSAppearance(named: .aqua)!)?.name.rawValue ?? "system"
}
print(look("#116C80", 0.85), look("#ffe066", 0.85), look("#116C80", 0.35), look("#116C80", 0.85, menu: false))
`

// A tinted dropdown is the chip's color behind the menu's text, so it takes
// the chip's ink: black text on a light bar's teal menu was unreadable.
func TestAStronglyTintedMenuTakesTheChipsInk(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, menuInkProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	want := "NSAppearanceNameDarkAqua NSAppearanceNameAqua system system"
	if got := strings.TrimSpace(string(out)); got != want {
		t.Errorf("menu appearance: got %q, want %q", got, want)
	}
}

const menuGlassProbe = `
import AppKit

guard #available(macOS 26, *) else { print("skip"); exit(0) }

/// Stands in for AppKit's own, which MenuGlass knows by this name.
final class NSPopupMenuWindow: NSWindow {}

func popup() -> (NSWindow, NSGlassEffectView) {
    let window = NSPopupMenuWindow(contentRect: NSRect(x: 0, y: 0, width: 50, height: 50), styleMask: .borderless,
                                   backing: .buffered, defer: true)
    let glass = NSGlassEffectView()
    window.contentView = glass
    return (window, glass)
}
let red = NSMenu(), plain = NSMenu(), other = NSMenu()
MenuGlass.follow({ red }) { Tint(color: "#a50a22", alpha: 1, style: .chip, size: .small, corner: .bottomRight, menu: true) }
MenuGlass.follow({ plain }) { Tint(color: "teal", alpha: 1, style: .chip, size: .small, corner: .bottomRight) }
for (name, menu) in [("red", red), ("plain", plain), ("other", other)] {
    let (window, glass) = popup()
    NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: menu)
    NotificationCenter.default.post(name: NSWindow.didUpdateNotification, object: window)
    NotificationCenter.default.post(name: NSMenu.didEndTrackingNotification, object: menu)
    // A popup still fading out, or another app menu's, is nobody's.
    NotificationCenter.default.post(name: NSWindow.didUpdateNotification, object: window)
    print("\(name) tinted \(glass.tintColor != nil) \(window.appearance?.name.rawValue ?? "system")")
}

// One window, with an appearance of AppKit's, used for each menu in turn.
let mixed = NSMenu()
var mixedTint: Tint?
let observers = MenuGlass.follow({ mixed }) { mixedTint }
let (window, glass) = popup()
window.appearance = NSAppearance(named: .vibrantLight)
func say(_ what: String) { print("\(what) tinted \(glass.tintColor != nil) \(window.appearance?.name.rawValue ?? "system")") }
func update() { NotificationCenter.default.post(name: NSWindow.didUpdateNotification, object: window) }
func show(_ what: String, _ menu: NSMenu, then: () -> Void = {}) {
    NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: menu)
    update()
    say(what)
    then()
    NotificationCenter.default.post(name: NSMenu.didEndTrackingNotification, object: menu)
}
func tint(_ color: String, _ alpha: CGFloat) -> Tint {
    Tint(color: color, alpha: alpha, style: .chip, size: .small, corner: .bottomRight, menu: true)
}
show("reused red", red)
show("reused other", other)
show("reused plain", plain)
show("no tint", mixed)
mixedTint = tint("#a50a22", 0.3)
show("faint", mixed)
mixedTint = tint("#a50a22", 1)
show("strong", mixed) {
    mixedTint = nil
    update()
    say("turned off")
    mixedTint = tint("#a50a22", 1)
    update()
    say("turned on")
}
observers.forEach { $0.remove() }
say("removed")
`

// Two tinted status items in one app each tint their own menu, and neither
// touches the other's or a menu that is not a status item's, even one drawn
// later in the same window.
func TestEachStatusItemTintsOnlyItsOwnMenu(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, menuGlassProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	if string(out) == "skip\n" {
		t.Skip("menus have no glass before macOS 26")
	}
	want := "red tinted true NSAppearanceNameDarkAqua\nplain tinted false system\nother tinted false system\n" + `reused red tinted true NSAppearanceNameDarkAqua
reused other tinted false NSAppearanceNameVibrantLight
reused plain tinted false NSAppearanceNameVibrantLight
no tint tinted false NSAppearanceNameVibrantLight
faint tinted true NSAppearanceNameVibrantLight
strong tinted true NSAppearanceNameDarkAqua
turned off tinted false NSAppearanceNameVibrantLight
turned on tinted true NSAppearanceNameDarkAqua
removed tinted false NSAppearanceNameVibrantLight
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const perchKitProbe = `
import AppKit

MainActor.assumeIsolated {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    defer { NSStatusBar.system.removeStatusItem(item) }
    item.button?.image = NSImage(systemSymbolName: "tray.full", accessibilityDescription: nil)
    item.perchTint(color: "teal", style: .chip, wrap: .all, badge: "12")
    func corner() -> CGFloat {
        guard let image = item.button?.image, let tiff = image.tiffRepresentation,
              let rep = NSBitmapImageRep(data: tiff) else { return -1 }
        return rep.colorAt(x: 1, y: rep.pixelsHigh / 2)?.alphaComponent ?? -1
    }
    let wide = item.button?.image?.size.width ?? 0
    let menu = NSMenu()
    item.menu = menu // attached after perchTint
    NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: menu)
    print("open patch \(corner())")
    NotificationCenter.default.post(name: NSMenu.didEndTrackingNotification, object: menu)
    print("closed patch \(corner())")
    item.perchTint(color: "teal", style: .chip, wrap: .all, badge: "")
    print("narrower \((item.button?.image?.size.width ?? 0) < wide)")
}
`

// PerchKit follows a menu attached after perchTint, and badge: "" clears a
// count the chip drew, which blanking the title could not.
func TestPerchKitFollowsALateMenuAndClearsABadge(t *testing.T) {
	got := runPerchKitProbe(t, perchKitProbe)
	for _, want := range []string{"open patch 0.0\n", "narrower true\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("probe output lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "closed patch 0.0\n") {
		t.Errorf("the patch stayed clear after the menu closed:\n%s", got)
	}
}

const perchKitOpenProbe = `
import AppKit

MainActor.assumeIsolated {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    defer { NSStatusBar.system.removeStatusItem(item) }
    let button = item.button!
    button.image = NSImage(systemSymbolName: "tray.full", accessibilityDescription: nil)
    func patch() -> String {
        let rep = NSBitmapImageRep(data: button.image!.tiffRepresentation!)!
        return rep.colorAt(x: 1, y: rep.pixelsHigh / 2)!.alphaComponent > 0.1 ? "patch" : "clear"
    }
    let first = NSMenu(), second = NSMenu()
    first.addItem(withTitle: "probe", action: nil, keyEquivalent: "")
    item.menu = first
    let timer = Timer(timeInterval: 0.1, repeats: false) { _ in
        MainActor.assumeIsolated {
            item.perchTint(color: "teal", style: .chip)
            print("tinted while open", patch())
            item.menu = second
            first.cancelTrackingWithoutAnimation()
        }
    }
    RunLoop.main.add(timer, forMode: .eventTracking)
    button.performClick(nil)
    print("closed", patch())
    NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: second)
    print("second open", patch())
    item.menu = first
    item.perchTint(color: "teal", style: .chip)
    print("replaced", patch())
    NotificationCenter.default.post(name: NSMenu.didEndTrackingNotification, object: second)
    print("second closed", patch())
}
`

// The menu that is open is the one that opened: a tint can first be asked for
// while it is, and the item can be given another before it closes.
func TestPerchKitKnowsWhichMenuIsOpen(t *testing.T) {
	want := "tinted while open clear\nclosed patch\nsecond open clear\nreplaced clear\nsecond closed patch\n"
	if got := runPerchKitProbe(t, perchKitOpenProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const perchKitTitleProbe = `
import AppKit

MainActor.assumeIsolated {
    for title in ["Ready", "  Ready "] {
        let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        defer { NSStatusBar.system.removeStatusItem(item) }
        let button = item.button!
        let position = button.imagePosition
        func say(_ what: String) {
            print("\(what) [\(button.title)]\(button.imagePosition == position ? "" : " hidden")")
        }
        button.image = NSImage(systemSymbolName: "tray.full", accessibilityDescription: nil)
        button.title = title
        item.perchTint(color: "teal")
        say("dot")
        item.perchTint(color: "teal", style: .chip)
        say("bare chip")
        item.perchTint(color: "teal", style: .chip, wrap: .all)
        say("chip")
        item.perchTint(color: nil)
        say("cleared")
        let menu = NSMenu()
        item.menu = menu
        NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: menu)
        say("open")
        NotificationCenter.default.post(name: NSMenu.didEndTrackingNotification, object: menu)
        item.perchTint(color: "teal", badge: "12")
        say("badge")
        item.perchTint(color: "teal", badge: "")
        say("no badge")
        item.perchTint(color: nil)
        say("cleared")
    }
}
`

// The title is the app's: a tint writes over it only to show a badge, and
// clearing the tint gives it back, spaces and all.
func TestPerchKitClearsATintBackToTheAppsTitle(t *testing.T) {
	want := ""
	for _, title := range []string{"Ready", "  Ready "} {
		held := " [" + title + "]"
		want += "dot" + held + "\nbare chip" + held + "\nchip" + held + " hidden\ncleared" + held + "\nopen" + held +
			"\nbadge [ 12]\nno badge" + held + " hidden\ncleared" + held + "\n"
	}
	if got := runPerchKitProbe(t, perchKitTitleProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const perchKitOwnProbe = `
import AppKit

MainActor.assumeIsolated {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    defer { NSStatusBar.system.removeStatusItem(item) }
    let button = item.button!, menu = NSMenu(), position = button.imagePosition
    item.menu = menu
    let icon = NSImage(systemSymbolName: "tray.full", accessibilityDescription: "Inbox")!
    button.image = icon
    @MainActor func chip(_ badge: String? = nil) -> CGFloat {
        item.perchTint(color: "teal", style: .chip, wrap: .all, badge: badge)
        return button.image!.size.width
    }
    func openAndClose() {
        NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: menu)
        NotificationCenter.default.post(name: NSMenu.didEndTrackingNotification, object: menu)
    }

    let bare = chip()
    button.title = "Ready"
    print("on the chip", chip() > bare, "and there alone", button.intrinsicContentSize.width < chip() + 10)
    print("said once", button.accessibilityLabel() ?? "", "[\(button.accessibilityTitle() ?? "")]")
    _ = chip("4")
    print("badge said once", button.accessibilityLabel() ?? "", "[\(button.accessibilityTitle() ?? "")]")
    button.title = ""
    print("title cleared", chip() == bare)
    item.perchTint(color: nil)
    print("stays cleared [\(button.title)]", button.image === icon, button.imagePosition == position)

    let title = NSAttributedString(string: "Ready", attributes: [.font: NSFont.boldSystemFont(ofSize: 9), .foregroundColor: NSColor.red])
    button.attributedTitle = title
    for badge in [nil, "4"] as [String?] {
        _ = chip(badge)
        item.perchTint(color: "teal", badge: badge)
        openAndClose()
        item.perchTint(color: nil)
        print("attributed title kept", button.attributedTitle.isEqual(to: title))
    }

    button.alphaValue = 0.4
    item.perchTint(color: "teal")
    openAndClose()
    print("faded", button.alphaValue < 0.41)
    item.perchTint(color: nil)
    print("alpha kept", abs(button.alphaValue - 0.4) < 0.001)
    button.alphaValue = 0.7
    openAndClose()
    print("left alone", abs(button.alphaValue - 0.7) < 0.001)
}
`

// perchTint draws over the button, and everything on it is still the app's to
// change while tinted and to have back after.
func TestPerchKitLeavesTheAppItsButton(t *testing.T) {
	want := `on the chip true and there alone true
said once Inbox, Ready []
badge said once Inbox, 4 []
title cleared true
stays cleared [] true true
attributed title kept true
attributed title kept true
faded true
alpha kept true
left alone true
`
	if got := runPerchKitProbe(t, perchKitOwnProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const perchKitTitleOnlyProbe = `
import AppKit

MainActor.assumeIsolated {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    defer { NSStatusBar.system.removeStatusItem(item) }
    let menu = NSMenu()
    item.menu = menu
    item.button!.title = "Ready"
    for badge in [nil, "12"] as [String?] {
        item.perchTint(color: "teal", style: .chip, wrap: .all, badge: badge)
        print("closed [\(item.button!.title)]")
        NotificationCenter.default.post(name: NSMenu.didBeginTrackingNotification, object: menu)
        print("open [\(item.button!.title)]")
        NotificationCenter.default.post(name: NSMenu.didEndTrackingNotification, object: menu)
    }
}
`

// With no image there is no chip, so the count that would sit on it stays in
// the button's title.
func TestPerchKitKeepsATitleWithNoChipToHoldIt(t *testing.T) {
	want := "closed [Ready]\nopen [Ready]\nclosed [ 12]\nopen [ 12]\n"
	if got := runPerchKitProbe(t, perchKitTitleOnlyProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const perchKitReleaseProbe = `
import AppKit
import ObjectiveC

// Every block observer registered while recording, and which were removed.
nonisolated(unsafe) var recording = false, added: [NSObject] = [], removed: [NSObject] = []
let add = #selector(NotificationCenter.addObserver(forName:object:queue:using:))
let addMethod = class_getInstanceMethod(NotificationCenter.self, add)!
typealias Add = @convention(c) (AnyObject, Selector, AnyObject?, AnyObject?, AnyObject?, AnyObject) -> NSObject
let realAdd = unsafeBitCast(method_getImplementation(addMethod), to: Add.self)
let recordAdd: @convention(block) (AnyObject, AnyObject?, AnyObject?, AnyObject?, AnyObject) -> NSObject = {
    let token = realAdd($0, add, $1, $2, $3, $4)
    if recording { added.append(token) }
    return token
}
method_setImplementation(addMethod, imp_implementationWithBlock(recordAdd))
let remove = #selector(NotificationCenter.removeObserver(_:) as (NotificationCenter) -> (Any) -> Void)
let removeMethod = class_getInstanceMethod(NotificationCenter.self, remove)!
typealias Remove = @convention(c) (AnyObject, Selector, NSObject) -> Void
let realRemove = unsafeBitCast(method_getImplementation(removeMethod), to: Remove.self)
let recordRemove: @convention(block) (AnyObject, NSObject) -> Void = {
    if added.contains($1) { removed.append($1) }
    realRemove($0, remove, $1)
}
method_setImplementation(removeMethod, imp_implementationWithBlock(recordRemove))

MainActor.assumeIsolated {
    autoreleasepool {
        let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        recording = true
        item.perchTint(color: "teal")
        recording = false
        print("follows \(added.count >= 3) before \(removed.count)")
        NSStatusBar.system.removeStatusItem(item)
    }
    RunLoop.main.run(until: Date(timeIntervalSinceNow: 0.2))
    print("left \(added.count - removed.count)")
}
`

// An app that removes a tinted status item and makes another leaves nothing
// following the first.
func TestPerchKitStopsFollowingAReleasedItem(t *testing.T) {
	want := "follows true before 0\nleft 0\n"
	if got := runPerchKitProbe(t, perchKitReleaseProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// runPerchKitProbe runs a probe that calls perchTint, and returns what it printed.
func runPerchKitProbe(t *testing.T, probe string) string {
	t.Helper()
	requireScreen(t) // puts an item in the menu bar for a moment
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	files := []backend.File{
		{Name: "Icon.swift", Body: iconSwift},
		{Name: "StatusItem.swift", Body: statusItemSwift(t)},
		{Name: "main.swift", Body: []byte(probe)},
	}
	out, err := exec.Command(compileProbe(t, swiftc, files)).CombinedOutput()
	if err != nil {
		t.Fatalf("probe: %v\n%s", err, out)
	}
	return string(out)
}

func statusItemSwift(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("runtime/icon/StatusItem.swift")
	if err != nil {
		t.Fatal(err)
	}
	return b
}
