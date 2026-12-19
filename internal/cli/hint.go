package cli

const (
	maxHintDistance = 2
	// minHintLength keeps one- and two-letter input from matching short
	// aliases such as go by chance.
	minHintLength = 3
)

// suggest returns the plain command name closest to input, if any name or
// alias is within maxHintDistance edits.
func suggest(input string) (string, bool) {
	best, bestDistance := "", maxHintDistance+1
	if len([]rune(input)) < minHintLength {
		return "", false
	}
	for _, spec := range allSpecs() {
		for _, name := range spec.allNames() {
			if d := editDistance(input, name); d < bestDistance {
				best, bestDistance = spec.Name, d
			}
		}
	}
	return best, best != ""
}

func allSpecs() []commandSpec {
	return append(append([]commandSpec{}, commandSpecs...),
		commandSpec{Name: "version"}, commandSpec{Name: "help"})
}

// editDistance is the optimal string alignment distance: insertions,
// deletions, substitutions and adjacent transpositions each cost one.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	rows := make([][]int, len(ra)+1)
	for i := range rows {
		rows[i] = make([]int, len(rb)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			rows[i][j] = cellDistance(rows, ra, rb, i, j)
		}
	}
	return rows[len(ra)][len(rb)]
}

func cellDistance(rows [][]int, ra, rb []rune, i, j int) int {
	cost := 1
	if ra[i-1] == rb[j-1] {
		cost = 0
	}
	d := min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
	if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
		d = min(d, rows[i-2][j-2]+1)
	}
	return d
}
