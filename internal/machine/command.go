package machine

// command is a control request run by the loop goroutine. Pause, resume, skip,
// stop and state implement it; the loop calls apply for each one it receives.
type command interface {
	apply(m *Machine)
}
