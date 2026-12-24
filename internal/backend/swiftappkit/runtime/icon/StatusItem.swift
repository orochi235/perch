// PerchKit's entry point: app.tint for a status item an app draws itself.
// Only the library compiles this file; generated apps draw through PerchRender.swift.

import AppKit
import ObjectiveC

public extension NSStatusItem {
    /// Tints the status item as `app.tint` does in menubar.yaml, with the same
    /// options and defaults. Set the button's image first; call again to change
    /// the tint, or pass nil to clear it. `color` is #rrggbb, #rrggbbaa, or a
    /// system color name, and the user's `tint` default replaces it. `badge` is
    /// the count beside the icon; left nil, it is the button's title.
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

/// Keeps what the app drew so the tint can be redrawn over it, as the menu
/// opens and closes, without the app's knowing.
@MainActor
final class TintPainter {
    private static var key = 0
    private weak var item: NSStatusItem?
    var tint: Tint?
    /// A badge the app passed, which wins over the title: with wrap: .all the
    /// title is blanked, so an app blanking it too could not be told apart.
    var badgeGiven: String?
    private var image: NSImage?
    /// The app's own title, as it gave it.
    private var title = ""
    private var drawn: (image: NSImage?, title: String)?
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
        // Whatever the button holds that this did not draw is the app's own.
        if button.image !== drawn?.image { image = button.image }
        if button.title != drawn?.title { title = button.title }
        let badge = badgeGiven ?? title.trimmingCharacters(in: .whitespaces)
        StatusButton.paint(image, tint: shownTint, badge: badge, dim: button.appearsDisabled,
                           menuOpen: menuOpen, on: button)
        // With nothing drawn over it, the app's title goes back as it was.
        if badgeGiven == nil, tint == nil || image == nil { button.title = title }
        drawn = (button.image, button.title)
    }
}
