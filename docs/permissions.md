# Permissions

The MVP includes a small policy engine that:

- auto-allows reads unless a deny pattern matches
- denies configured shell command patterns
- asks for shell execution by default

Interactive approval UX and sandboxed execution remain follow-up work.
