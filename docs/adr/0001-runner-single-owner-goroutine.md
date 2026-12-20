# Runner state is owned by one goroutine

The session runner keeps all mutable state in a single goroutine that selects over the phase timer, a command channel (pause, resume, skip, stop, state queries) and the context. Control calls from the agent's socket server send commands and wait for the reply; `State()` returns an immutable snapshot taken inside the loop. We chose this over mutexes so transitions are serialised by construction, `-race` stays clean, and the fake-clock tests are deterministic. Listeners are called inline from this goroutine and must not block.
