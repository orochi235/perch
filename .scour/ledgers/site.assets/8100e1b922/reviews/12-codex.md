## Escape can close the pointer's submenu while leaving the keyboard's submenu open
- where: internal/site/assets/layout.html:80 (Escape keydown handler)
- scenario: On the Jobs recipe at desktop width, park the pointer on the second job and Tab to the first job. Both submenus open. Escape closes the second job's submenu because it comes later in the document, leaving the first job's focused submenu open. Escape should dismiss the submenu in the active keyboard path first.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: document order breaks ties between hover and keyboard focus
- confidence: sure

## Mobile navigation stays ahead of the article in keyboard order when JavaScript is disabled
- where: internal/site/assets/layout.html:23 (sidebar markup)
- scenario: Open the schema reference at phone width with JavaScript disabled and Tab past the site header. The visually lower sidebar receives focus through its page and section links before any article link. Tab jumps below a long article and later back up to it. The narrow layout should keep visual order and keyboard order aligned in its script-free mode as well.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: the narrow CSS order depends on JavaScript to synchronize document order
- confidence: sure

## A touch-only tablet can get the desktop hover-dependent submenus
- where: internal/site/assets/site.css:399 (submenu visibility rules)
- scenario: Open the Jobs recipe on a landscape touch-only tablet with a CSS viewport wider than 940px. The Logs and Kill rows are hidden until a hover or keyboard focus state, and the preview has no tap handler to open them. On touch browsers without persistent synthesized hover or tap focus on the submenu div, the child rows are inaccessible by touch. The inline submenu presentation should cover touch-only devices at these widths.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: line
- cause: the inline submenu fallback tests width alone
- confidence: likely

## Text enlargement can put linked headings under the sticky header
- where: internal/site/assets/site.css:52 (html scroll padding)
- scenario: At a 500 CSS pixel viewport, use Firefox's text-only zoom at 200% and follow a reference link to a subsection. The enlarged navigation wraps below the brand and can itself wrap across lines. The header then exceeds the fixed 72px offset, so it covers the linked heading. The scroll offset should clear the header at its rendered height.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: function
- cause: fragment scroll padding uses viewport width as a proxy for header height
- confidence: likely

## Forced colors remove the keyboard focus indicator from submenu rows
- where: internal/site/assets/site.css:375 (submenu focus rule)
- scenario: In Edge with Windows Contrast Themes enabled, Tab to a job in the Jobs preview. The row's focus rule removes its outline, and forced colors replace the accent fill and foreground with system colors. The submenu appears, but the focused row itself has no visible focus marker. The row should retain a focus indicator in forced colors.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: keyboard focus relies on author foreground and background colors alone
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 5 findings, files read: 2 -->
