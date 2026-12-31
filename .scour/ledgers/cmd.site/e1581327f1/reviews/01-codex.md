## An unusable serve address still replaces the built site
- where: cmd/site/main.go:42 (run)
- scenario: Run the documented build-and-serve command while another local server already holds port 8080. The command renders the previews and publishes a replacement at the output path before it attempts to bind, then exits with an address-in-use error. It should reserve the requested listener before doing the build so that a startup failure leaves the previous output intact.
- evidence: read
- severity: low
- fix: cmd/site/main_test.go
- size: function
- cause: listener acquisition happens after publication
- confidence: sure

## The documented wildcard listener prints a wildcard as the browser destination
- where: cmd/site/main.go:70 (serveDir)
- scenario: Start the documented `-serve [::]:8080` and open the printed URL from another device on the same network. The server is listening on the Mac's network interfaces, but the printed `http://[::]:8080` has no destination identifying the Mac. The command should report a usable local URL and identify the wildcard separately as its bind address.
- evidence: read
- severity: low
- fix: cmd/site/main_test.go
- size: function
- cause: wildcard bind address reused as a client destination
- confidence: sure

## Files read

cmd/site/main.go

<!-- done: 2 findings, files read: 1 -->
