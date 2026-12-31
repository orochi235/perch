## The Jobs submenu can close as the pointer moves straight toward it
- where: internal/site/assets/site.css:400 (.row > .submenu)
- scenario: On the Jobs recipe at desktop width, hover a job row and move the pointer horizontally left from the title toward Logs. The absolutely positioned popup uses grid row 3 as its containing block, so top: -6px offsets it from below the title row. The pointer can leave the parent above the popup, closing it before it can enter. The popup should start beside the owning row so the pointer can cross directly.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: desktop popup positioned against inline submenu grid area
- confidence: sure

## Resizing can scroll to a sidebar link that was already hidden under the header
- where: internal/site/assets/layout.html:94 (sidebar IntersectionObserver)
- scenario: Focus a desktop sidebar link, then scroll down until the sticky header completely covers it while its rectangle is still inside the viewport. Resize across 940px. The observer still reports isIntersecting because the header's overlay does not clip the link's intersection rectangle. placeSidebar scrolls to the sidebar at the end of the article, pulling the reader away from what was visible before the resize.
- evidence: read
- severity: low
- fix:
- size: function
- cause: visibility test ignores sticky header
- confidence: sure

## Keyboard users can be unable to scroll wide code samples
- where: internal/site/assets/site.css:171 (pre horizontal scrolling)
- scenario: Open the Jobs recipe in Safari at a narrow width and use only the keyboard. The long YAML lines sit inside a horizontally scrolling pre whose only child is code. Neither the pre nor its contents takes focus, so the arrow keys cannot pan that region to reveal the clipped end of the line.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go, internal/site/render.go, internal/site/build.go
- size: line
- cause: scroll containers have no keyboard focus target
- confidence: likely

## Desktop keyboard users must tab through the entire sidebar to reach article links
- where: internal/site/assets/layout.html:34 (sidebar and main)
- scenario: On a desktop-width documentation page, use Tab to reach the first link in the article. After the four header navigation links, focus must traverse all sidebar page and heading links before it reaches the article. A keyboard user needs a way to bypass the repeated navigation.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: repeated navigation precedes main with no skip link
- confidence: sure

## Forced colors erase the menu's separator lines
- where: internal/site/assets/site.css:391 (.sep)
- scenario: Read the busy Jobs preview in a Windows contrast theme in Edge. The divider above the job group and the divider above Quit are empty elements painted only with background. Forced colors replace their backgrounds with the canvas color, so the grouping the YAML's separator entries request disappears.
- evidence: read
- severity: low
- fix:
- size: line
- cause: separator uses a background fill without a border
- confidence: sure

## Safari 13 cannot reveal desktop preview submenus
- where: internal/site/assets/site.css:411 (submenu reveal selector)
- scenario: Open Jobs in desktop Safari 13, which layout.html explicitly handles for sidebar media-query changes. Hover or focus a job row. Safari 13 discards the reveal selector containing :is(), so the submenu stays display: none and the preview never shows Logs or Kill.
- evidence: read
- severity: low
- fix:
- size: line
- cause: sole reveal selector uses unsupported pseudo-class
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 6 findings, files read: 2 -->
