package day2

var distance = map[rune]int{
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
	'r': 6,
}

func calculateDistance(programm string) int {
	res := 0

	curr := 0
	for _, c := range programm {
		nextPointer, dist := next(curr, c)
		curr = nextPointer
		res += dist
	}

	return res
}

func next(curr int, command rune) (int, int) {
	next := distance[command]

	res := 0
	if next <= curr {
		res += 6 - curr
		curr = 0
	}

	res += distance[command] - curr
	curr = distance[command] % 6

	return curr, res
}

func reorderProgramm(programm string) int {
	commands := map[rune]int{}
	for _, c := range programm {
		commands[c] = commands[c] + 1
	}

	// r -> v -> b -> g -> y -> o

	res := 0
	curr := 0

	for _, c := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		v, ok := commands[c]
		if !ok {
			continue
		}

		nextPointer, dist := next(curr, c)
		curr = nextPointer

		res += dist
		if v > 1 {
			res += (v - 1) * 6
		}
	}

	return res
}
