## Escape closes a different Jobs submenu when the pointer and keyboard are on separate rows
- where: internal/site/assets/layout.html:80 (Escape keydown handler)
- scenario: On the Jobs recipe in the busy state, Tab to the first job and leave the pointer over the third. Both flyouts open. Escape searches the rows backwards and closes the third job under the pointer while the first job's keyboard-open submenu stays visible. Escape should dismiss the submenu the keyboard is using first.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: function
- cause: reverse DOM order substitutes for active submenu ownership
- confidence: sure

## State tabs hide their fallback before their click handlers are installed
- where: internal/site/assets/layout.html:7 (preview initialization)
- scenario: Open the Jobs recipe in desktop Safari 13, where MediaQueryList exposes addListener but lacks addEventListener. The head script enables the JS-only CSS before the footer throws at narrow.addEventListener. The busy state remains visible alongside inert busy, quiet and unreachable buttons, and the other states are hidden. All three named states should remain readable when the switcher cannot initialize.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: eager enhancement flag and initialization coupled to sidebar API
- confidence: sure

## Escape throws on Safari versions that can still open the Jobs flyouts
- where: internal/site/assets/layout.html:80 (Escape keydown handler)
- scenario: On Safari 15.3, open a Jobs flyout with Tab and press Escape. Array.prototype.findLast is absent, so the handler throws and the flyout stays open. The focus and hover interaction already works in this browser, so Escape should dismiss it.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: line
- cause: unguarded newer Array method
- confidence: sure

## Narrow pages put the sidebar after the article visually but before it in the fallback tab order
- where: internal/site/assets/layout.html:23 (sidebar markup)
- scenario: Disable JavaScript and open the Jobs recipe in a phone-width window. The sidebar renders underneath the article, but after the top navigation, Tab jumps down to the sidebar and traverses its links before returning to the article. The reading and tab order should follow the displayed narrow layout.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: design
- cause: responsive visual order depends on scripting to match document order
- confidence: sure

## The artwork preview undersizes the icons it is meant to demonstrate
- where: internal/site/assets/site.css:290 (artwork icon sizing)
- scenario: Open Custom icons and compare a passing CI preview to the app it builds. Its PNG is 13px high in the preview's 24px menu bar, while the runtime draws it 19pt high in a 24pt bar. The same shared CSS also makes a documented menu-row asset 13px high, while MenuIcon.menuImage draws it at 16pt.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: status and menu artwork share the 13px symbol size
- confidence: sure

## An outline badge fades the configured foreground along with its border
- where: internal/site/assets/site.css:301 (outline badge styling)
- scenario: In a preview of a documented badge such as `{text: ready, fg: "#a15531"}` with no background, the badge text and any symbol are painted at 70% opacity against the menu. The emitted app draws the foreground at full strength and applies alpha only to the outline stroke.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: element opacity applied instead of stroke opacity
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 6 findings, files read: 2 -->
