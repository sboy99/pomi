# Glossary

Code uses the plain term. The cat term appears only in CLI aliases, flags and user-facing text.

| Plain term (code) | Cat term | Meaning |
| --- | --- | --- |
| **Session** | purr | One run of the timer: a number of rounds, started and ended as a unit. Only one at a time. |
| **Round** | life | One focus phase followed by one break phase. A session has a fixed number of rounds, or runs until stopped when the count is 0. |
| **Phase** | | A single timed stretch of a session, either focus or break. |
| **Focus** | pomo | The working phase of a round. |
| **Break** | doro | The resting phase of a round. |
| **Preset** | mood | A named pair of focus and break lengths. Two exist: short (kitten, 25/5) and long (tiger, 50/10). |
| **Warning lead** | whiskers | How long before a phase ends the warning cue plays. 0 disables it. |
| **Cue** | | A sound or notification fired at a fixed offset within a phase. |
| **Agent** | | The background process that owns the running session and the menu bar. Terminal views attach to it and never own the timer. |
| **Pause** | loaf | Freezes the remaining time of the current phase. |
| **Resume** | wake | Carries on after a pause. |
| **Skip** | hop | Jumps to the next phase. |
| **Status** | peek | A one-line report of phase, time left and round. |
| **Stop** | | Ends the session early and shows the summary. |
| **Plan** | | The ordered sequence of phases for a session, derived from focus length, break length and round count. Unbounded when rounds is 0. |
| **Runner** | | The part of a session that moves through the plan phase by phase and reacts to pause, resume, skip and stop. |
| **Event** | | A fact the runner announces: a phase starting, a cue firing, a pause, the session ending. Outputs react to events and never drive the runner. |
| **Listener** | | Anything that receives events, such as sound, notifications, the terminal view or the menu bar. |
| **State** | | A point-in-time snapshot of a session: phase, time left, round, paused or not. |
| **Summary** | | The end-of-session report. A session ends either completed (the last break finished or was skipped) or stopped (ended early). |
| **Clock** | | The session's source of time, so timing can be replaced in tests. |
