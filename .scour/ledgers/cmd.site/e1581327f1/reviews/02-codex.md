## The preview server advertises a wildcard address as the URL to open
- where: cmd/site/main.go:70 (serveDir)
- scenario: Run the documented `go run ./cmd/site -serve '[::]:8080'`. The listener binds all interfaces, but the command prints `http://[::]:8080` as the preview URL. For example, a developer with an HTTP proxy and a bypass list containing `localhost` and `127.0.0.1` sends that URL to the proxy instead of reaching the local listener. The announced URL should use a concrete loopback address, with the port the listener actually opened.
- evidence: read
- severity: low
- fix: cmd/site/main_test.go
- size: function
- cause: listener bind address reused as client destination
- confidence: sure

## Files read

cmd/site/main.go

<!-- done: 1 findings, files read: 1 -->
