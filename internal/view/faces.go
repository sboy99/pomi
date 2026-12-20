package view

import "github.com/sboy99/pomi/internal/machine"

// face returns the three-line cat for a phase kind, padded so the text
// columns that follow line up.
func face(kind machine.PhaseKind) [3]string {
	eyes := "o.o"
	if kind == machine.PhaseBreak {
		eyes = "-.-"
	}
	return [3]string{
		`   /\_/\     `,
		"  ( " + eyes + " )    ",
		`   > ^ <     `,
	}
}
