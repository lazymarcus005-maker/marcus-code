# Tracing

Every prompt run creates:

- a session row in `.marcus/marcus.db`
- model call, observation, and final events

Use `marcus trace latest` or `marcus resume` to inspect stored history.
