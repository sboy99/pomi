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
