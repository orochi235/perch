## The documented wildcard bind prints an unusable browser URL
- where: cmd/site/main.go:70 (serveDir)
- scenario: Run the documented `go run ./cmd/site -serve '[::]:8080'` and open the URL printed after “serving”. It uses `http://[::]:8080`, whose host is the IPv6 unspecified bind address. A browser such as Chrome rejects that destination even though the server is listening. The command should print a connectable local URL such as `http://localhost:8080` while keeping the wildcard listener.
- evidence: read
- severity: medium
- fix: cmd/site/main_test.go
- size: function
- cause: listener bind address reused as the browser destination
- confidence: sure

## Files read
cmd/site/main.go

<!-- done: 1 findings, files read: 1 -->
