// PerchKit's entry point: app.tint for a status item an app draws itself.
// Only the library compiles this file; generated apps draw through PerchRender.swift.

import AppKit
import ObjectiveC

public extension NSStatusItem {
    /// Tints the status item as `app.tint` does in menubar.yaml, with the same
    /// options and defaults. Set the button's image first; call again to change
    /// the tint, or pass nil to clear it. `color` is #rrggbb, #rrggbbaa, or a
    /// system color name, and the user's `tint` default replaces it. `badge` is
    /// the count beside the icon, in place of the button's title; left nil, the
    /// title stays, and "" hides it.
    @MainActor
    func perchTint(color: String?, style: Tint.Style = .dot, size: Tint.Size = .small,
                   corner: Tint.Corner = .bottomRight, wrap: Tint.Wrap = .icon, menu: Bool = false,
                   opacity: CGFloat? = nil, badge: String? = nil) {
        let painter = TintPainter.of(self)
        painter.badgeGiven = badge
        painter.tint = color.map { color in
            let (base, alpha) = Tint.split(color)
            return Tint(color: base, alpha: opacity ?? alpha ?? (style == .chip ? Tint.chipAlpha : 1),
                        style: style, size: size, corner: corner, wrap: wrap, menu: menu)
        }
        painter.paint()
    }
}

extension Tint {
    /// A #rrggbbaa color's #rrggbb and alpha; any other color as given.
    static func split(_ color: String) -> (String, CGFloat?) {
        guard color.hasPrefix("#"), color.count == 9, let a = hex(color.suffix(2), digits: 2) else { return (color, nil) }
        return (String(color.prefix(7)), CGFloat(a) / 255)
    }
}

/// One of the button's properties, drawn over. Whatever the button holds that
/// was not put there from here is the app's own.
@MainActor
private struct Covered<Value> {
    let path: ReferenceWritableKeyPath<NSStatusBarButton, Value>
    let same: (Value, Value) -> Bool
    private var over: (own: Value, drawn: Value)?

    init(_ path: ReferenceWritableKeyPath<NSStatusBarButton, Value>, same: @escaping (Value, Value) -> Bool) {
        self.path = path
        self.same = same
    }

    /// The app's value, drawn over or not.
    func own(on button: NSStatusBarButton) -> Value {
        let held = button[keyPath: path]
        guard let over, same(held, over.drawn) else { return held }
        return over.own
    }

    mutating func draw(on button: NSStatusBarButton, _ write: (NSStatusBarButton) -> Void) {
        let own = own(on: button)
        write(button)
        // As the button gives it back, which can differ from what it was given.
        over = (own, button[keyPath: path])
    }

    /// Puts the app's value back.
    mutating func clear(on button: NSStatusBarButton, _ write: (NSStatusBarButton, Value) -> Void) {
        guard let over else { return }
        if same(button[keyPath: path], over.drawn) { write(button, over.own) }
        self.over = nil
    }

    mutating func clear(on button: NSStatusBarButton) {
        let path = path
        clear(on: button) { $0[keyPath: path] = $1 }
    }
}

/// Draws the tint over what the app gave the button, and again as the menu
/// opens and closes, without the app's knowing.
@MainActor
final class TintPainter {
    private static var key = 0
    private weak var item: NSStatusItem?
    var tint: Tint?
    /// A badge the app passed, drawn instead of the title it gave the button.
    var badgeGiven: String?
    private var image = Covered(\.image) { $0 === $1 }
    private var title = Covered(\.attributedTitle) { $0.isEqual(to: $1) }
    /// Hides the title, which the button goes on holding. Giving a title to a
    /// button that shows only its image makes AppKit overlap the two.
    private var position = Covered(\.imagePosition) { $0 == $1 || $0 == .imageOverlaps }
    private var alpha = Covered(\.alphaValue, same: ==)
    private var menuOpen = false
    private var observers: [Observer] = []

    private init(_ item: NSStatusItem) { self.item = item }

    deinit { observers.forEach { $0.remove() } }

    static func of(_ item: NSStatusItem) -> TintPainter {
        if let painter = objc_getAssociatedObject(item, &key) as? TintPainter { return painter }
        let painter = TintPainter(item)
        objc_setAssociatedObject(item, &key, painter, .OBJC_ASSOCIATION_RETAIN_NONATOMIC)
        // The first tint can come while the menu is open, which is when AppKit
        // highlights a button that has one.
        let showing = item.button?.isHighlighted == true ? item.menu : nil
        painter.menuOpen = showing != nil
        painter.observers = MenuGlass.follow({ [weak item] in item?.menu }, showing: showing) { [weak painter] in
            MainActor.assumeIsolated { painter?.shownTint }
        } + StatusButton.follow({ [weak item] in item?.menu }, showing: showing) { [weak painter] open in
            MainActor.assumeIsolated {
                painter?.menuOpen = open
                painter?.paint()
            }
        }
        return painter
    }

    private var shownTint: Tint? {
        tint.map { var t = $0; t.name = Prefs.tint(or: t.name); return t }
    }

    func paint() {
        guard let item, let button = item.button else { return }
        guard tint != nil || badgeGiven != nil else {
            image.clear(on: button)
            alpha.clear(on: button)
            clearTitle(on: button)
            position.clear(on: button)
            return
        }
        let badge = badgeGiven.map(StatusButton.oneLine)
        let text = badge ?? StatusButton.oneLine(title.own(on: button).string.trimmingCharacters(in: .whitespaces))
        let (drawn, onChip) = StatusButton.icon(image.own(on: button), tint: shownTint, badge: text, menuOpen: menuOpen)
        image.draw(on: button) { $0.image = drawn }
        let fade = alpha.own(on: button) * MenuIcon.alpha(of: drawn, on: button)
        alpha.draw(on: button) { $0.alphaValue = fade }
        if let badge, !badge.isEmpty, !onChip {
            title.draw(on: button) { $0.title = StatusButton.title(badge) }
        } else {
            clearTitle(on: button)
        }
        // Last, since a title set after it would show.
        if onChip || badge == "" {
            position.draw(on: button) { $0.imagePosition = .imageOnly }
        } else {
            position.clear(on: button)
        }
    }

    /// A title the app gave as plain text goes back as that, so AppKit still
    /// colors it.
    private func clearTitle(on button: NSStatusBarButton) {
        title.clear(on: button) { button, own in
            button.title = own.string
            if !button.attributedTitle.isEqual(to: own) { button.attributedTitle = own }
        }
    }
}
