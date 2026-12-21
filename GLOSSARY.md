# Pomi

A cat-themed pomodoro timer. A background daemon owns the running session; the terminal and the menu bar are views onto it.

## Language

**Session**:
One run of the timer, made of lives, each a focus phase then a break, owned by the daemon.
_Avoid_: Timer, run

**Life**:
One focus-plus-break round of a session.
_Avoid_: Round, cycle, iteration

**Live view**:
The interactive terminal display of a session, with pause, skip and quit keys.
_Avoid_: Dashboard, TUI, UI

**Watch**:
Bring the live view of an already running session back to the terminal; also spelled `pet`. Leaving the live view with `q` does not end the session.
_Avoid_: Attach, reattach, foreground

**Peek**:
Print a one-line status of the session without opening the live view.
_Avoid_: Status check, poll

**Background session**:
A session running in the daemon with no live view open, for example after a quiet start or after leaving the live view.
_Avoid_: Detached session, headless session
