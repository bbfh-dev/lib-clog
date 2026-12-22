# Clog

a Go library for clogging the input & output: syslog, stdin, stdout, stderr; with optional ansi-based formatting.

[Go Documentation](https://pkg.go.dev/codeberg.org/bbfh/lib-clog)

- No error handling (if the log message doesn't come through — so be it);
- Toggle ansi escape sequences (with optional automatic detection based on output `*os.File`).
