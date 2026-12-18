package guided

import (
	"strconv"
	"strings"
)

var englishUnits = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19,
}

var englishTens = map[string]int{
	"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
}

// englishNumbers writes the English numbers of a key in digits (twenty two
// is 22, two hundred and five is 205), up to 999 999, so an answer can give
// either.
func englishNumbers(key string) string {
	words := strings.Fields(key)
	out := make([]string, 0, len(words))
	for i := 0; i < len(words); {
		if n, size := englishNumber(words[i:]); size > 0 {
			out = append(out, strconv.Itoa(n))
			i += size
			continue
		}
		out = append(out, words[i])
		i++
	}

	return strings.Join(out, " ")
}

// englishNumber reads the number the words start with: how much it is, and
// how many words it takes (0 for none).
func englishNumber(words []string) (int, int) {
	n, size := belowThousand(words)
	if size == 0 || size >= len(words) || words[size] != "thousand" {
		return n, size
	}
	n, size = n*1000, size+1
	if rest, more := afterAnd(words[size:], belowThousand); more > 0 {
		n, size = n+rest, size+more
	}

	return n, size
}

func belowThousand(words []string) (int, int) {
	n, size := belowHundred(words)
	if size == 0 || size >= len(words) || words[size] != "hundred" || n == 0 || n > 9 {
		return n, size
	}
	n, size = n*100, size+1
	if rest, more := afterAnd(words[size:], belowHundred); more > 0 {
		n, size = n+rest, size+more
	}

	return n, size
}

func belowHundred(words []string) (int, int) {
	if len(words) == 0 {
		return 0, 0
	}
	if n, ok := englishUnits[words[0]]; ok {
		return n, 1
	}
	tens, ok := englishTens[words[0]]
	if !ok {
		return 0, 0
	}
	if len(words) > 1 {
		if unit, ok := englishUnits[words[1]]; ok && unit > 0 && unit < 10 {
			return tens + unit, 2
		}
	}

	return tens, 1
}

// afterAnd reads a number that may follow "and" (a hundred and five).
func afterAnd(words []string, read func([]string) (int, int)) (int, int) {
	if len(words) > 1 && words[0] == "and" {
		if n, size := read(words[1:]); size > 0 && n > 0 {
			return n, size + 1
		}
		return 0, 0
	}
	if n, size := read(words); size > 0 && n > 0 {
		return n, size
	}

	return 0, 0
}

// numberConnectors join tens and units in a language that writes them apart
// (treinta y dos).
var numberConnectors = map[string]string{"es": "y", "la": "et"}

// joinNumbers writes the numbers a key spells in several words as one: 20 2
// is 22, 100 20 is 120, 2 1000 is 2000, and treinta y dos, written 30 y 2,
// is 32. Only tens join units across the connector, so the time las diez y
// cinco (10 y 5) stays as it is.
func joinNumbers(key, language string) string {
	words := strings.Fields(key)
	out := make([]string, 0, len(words))
	for i := 0; i < len(words); {
		n, err := strconv.Atoi(words[i])
		if err != nil || n < 0 {
			out = append(out, words[i])
			i++
			continue
		}
		total, current, j := 0, n, i+1
		for j < len(words) {
			next, connected := words[j], false
			if c := numberConnectors[language]; c != "" && next == c && j+1 < len(words) {
				next, connected = words[j+1], true
			}
			v, err := strconv.Atoi(next)
			if err != nil || v <= 0 {
				break
			}
			switch {
			case connected:
				if current < 30 || current > 90 || current%10 != 0 || v > 9 {
					break
				}
				current += v
				j += 2
				continue
			case v >= 1000 && current > 0 && current < 1000:
				total += current * v
				current = 0
				j++
				continue
			case v == 100 && current > 0 && current < 10:
				current *= 100
				j++
				continue
			case v < 1000 && current%place(v) == 0 && current > v:
				current += v
				j++
				continue
			case v < 1000 && current == 0 && total > 0:
				current = v
				j++
				continue
			}
			break
		}
		out = append(out, strconv.Itoa(total+current))
		i = j
	}

	return strings.Join(out, " ")
}

// place is the power of ten above a number's first digit: 10 for 7, 100 for
// 20 or 99.
func place(n int) int {
	p := 10
	for n >= p {
		p *= 10
	}

	return p
}
