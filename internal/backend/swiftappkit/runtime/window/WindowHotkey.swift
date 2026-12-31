// Emitted only when menubar.yaml declares both a window: and an app.hotkey.
//
// Keeps the hotkey off the main menu's own shortcuts on whatever keyboard layout
// is in use.

import AppKit
import Carbon.HIToolbox

/// The hotkey of an app with a window. It is a key by its place on the keyboard,
/// and a menu matches a shortcut by the character typed, so which of the main
/// menu's shortcuts it would take depends on the layout. While it would take one,
/// the app runs without it: cmd+y is Undo on a German keyboard.
final class PerchWindowHotkey: NSObject {
    /// One of the main menu's shortcuts.
    struct Command {
        let title: String
        let key: String
        let modifiers: NSEvent.ModifierFlags
    }

    private(set) var hotkey: PerchHotkey?
    private let key: Int
    private let modifiers: Int
    private let name: String
    private let refused: String
    private let commands: [Command]
    private let layout: () -> TISInputSource?
    private let fire: () -> Void
    /// The command last logged as in the way.
    private var logged: String?

    /// name is the hotkey as menubar.yaml writes it, and refused is what to log
    /// when the system refuses it.
    init(key: Int, modifiers: Int, name: String, refused: String, menu: NSMenu?,
         layout: @escaping () -> TISInputSource? = { TISCopyCurrentKeyboardLayoutInputSource()?.takeRetainedValue() },
         fire: @escaping () -> Void) {
        self.key = key
        self.modifiers = modifiers
        self.name = name
        self.refused = refused
        // Read once: AppKit adds items of its own to these menus later.
        commands = menu.map(Self.commands) ?? []
        self.layout = layout
        self.fire = fire
        super.init()
        follow()
        // Immediately, or it would wait for the app to be active, which one in
        // the menu bar seldom is.
        DistributedNotificationCenter.default().addObserver(
            self, selector: #selector(follow), name: Notification.Name(kTISNotifySelectedKeyboardInputSourceChanged as String),
            object: nil, suspensionBehavior: .deliverImmediately)
    }

    deinit { DistributedNotificationCenter.default().removeObserver(self) }

    /// Holds the hotkey or lets it go, as the layout in use now has it.
    @objc func follow() {
        let taken = layout().flatMap { Self.command(key: key, modifiers: modifiers, among: commands, layout: $0) }
        if let taken {
            hotkey = nil
            if taken != logged {
                NSLog("%@", "perch: on this keyboard layout the hotkey \(name) is \(taken) in the window's menu; running without it")
            }
        } else if hotkey == nil {
            hotkey = PerchHotkey(key: key, modifiers: modifiers, fire: fire)
            if hotkey == nil { NSLog("%@", refused) }
        }
        logged = taken
    }

    /// Every shortcut in menu and its submenus.
    static func commands(in menu: NSMenu) -> [Command] {
        menu.items.flatMap { item -> [Command] in
            if let sub = item.submenu { return commands(in: sub) }
            if item.keyEquivalent.isEmpty { return [] }
            return [Command(title: item.title, key: item.keyEquivalent, modifiers: item.keyEquivalentModifierMask)]
        }
    }

    /// The title of the command that pressing the key would choose, if any.
    static func command(key: Int, modifiers: Int, among commands: [Command], layout: TISInputSource) -> String? {
        let plain = character(key, 0, layout)
        // Some layouts type other characters while Command is held.
        let held = modifiers & cmdKey == 0 ? plain : character(key, cmdKey, layout) ?? plain
        let shift = modifiers & shiftKey != 0
        // Command can undo what Shift does, and a menu does not go by that.
        let withShift = character(key, held == plain ? shiftKey : cmdKey | shiftKey, layout)
        let shifted = withShift == held ? nil : withShift
        let others: [(Int, NSEvent.ModifierFlags)] = [(cmdKey, .command), (optionKey, .option), (controlKey, .control)]
        return commands.first { command in
            guard others.allSatisfy({ (modifiers & $0 != 0) == command.modifiers.contains($1) }) else { return false }
            if command.modifiers.contains(.shift) { return shift && (command.key == held || command.key == shifted) }
            // A + is a shortcut without Shift, though typing it can take one.
            return command.key == (shift ? shifted : held)
        }?.title
    }

    /// What the key types on a layout, or nil for nothing.
    private static func character(_ key: Int, _ modifiers: Int, _ layout: TISInputSource) -> String? {
        guard let property = TISGetInputSourceProperty(layout, kTISPropertyUnicodeKeyLayoutData) else { return nil }
        let data = Unmanaged<CFData>.fromOpaque(property).takeUnretainedValue() as Data
        var dead: UInt32 = 0, length = 0
        var typed = [UniChar](repeating: 0, count: 4)
        let status = data.withUnsafeBytes { bytes in
            UCKeyTranslate(bytes.bindMemory(to: UCKeyboardLayout.self).baseAddress, UInt16(key), UInt16(kUCKeyActionDown),
                           UInt32(modifiers >> 8) & 0xFF, UInt32(LMGetKbdType()), OptionBits(kUCKeyTranslateNoDeadKeysMask),
                           &dead, typed.count, &length, &typed)
        }
        return status == noErr && length > 0 ? String(utf16CodeUnits: typed, count: length) : nil
    }
}
