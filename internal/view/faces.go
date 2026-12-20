package view

// mood is the cat's expression, derived from the session state.
type mood int

const (
	moodFocus mood = iota
	moodBreak
	moodPaused
	moodWarning
)

// face returns the three-line cat for a mood, padded so the text columns that
// follow line up.
func face(m mood) [3]string {
	return [3]string{
		`   /\_/\     `,
		"  ( " + eyes(m) + " )    ",
		`   > ^ <     `,
	}
}

func eyes(m mood) string {
	switch m {
	case moodBreak:
		return "-.-"
	case moodPaused:
		return "^.^"
	case moodWarning:
		return "O.O"
	}
	return "o.o"
}
