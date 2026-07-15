package zebra

type Solution struct {
	DrinksWater string
	OwnsZebra   string
}

type House struct {
	ID          int
	Color       string
	Nationality string
	Pet         string
	Drink       string
	Hobby       string
}

var colors = []string{"red", "green", "ivory", "yellow", "blue"}
var nationalities = []string{"Englishman", "Ukrainian", "Norwegian", "Spaniard", "Japanese"}
var pets = []string{"snail", "dog", "horse", "fox", "zebra"}
var drinks = []string{"coffee", "orange", "water", "milk", "tea"}
var hobbies = []string{"paint", "chess", "football", "reading", "dancer"}

// SolvePuzzle solves the zebra puzzle via backtracking: each house is
// assigned one value from each category (all values used exactly once
// across the 5 houses), pruning as soon as a constraint is violated.
func SolvePuzzle() Solution {
	houses := make([]House, 5)
	for i := range houses {
		houses[i].ID = i + 1
	}

	usedColor := map[string]bool{}
	usedNat := map[string]bool{}
	usedPet := map[string]bool{}
	usedDrink := map[string]bool{}
	usedHobby := map[string]bool{}

	var result Solution
	found := false

	var backtrack func(pos int) bool
	backtrack = func(pos int) bool {
		if pos == len(houses) {
			if !verifyFinal(houses) {
				return false
			}
			for _, h := range houses {
				if h.Drink == "water" {
					result.DrinksWater = h.Nationality
				}
				if h.Pet == "zebra" {
					result.OwnsZebra = h.Nationality
				}
			}
			found = true
			return true
		}

		for _, c := range colors {
			if usedColor[c] {
				continue
			}
			for _, n := range nationalities {
				if usedNat[n] {
					continue
				}
				for _, p := range pets {
					if usedPet[p] {
						continue
					}
					for _, d := range drinks {
						if usedDrink[d] {
							continue
						}
						for _, h := range hobbies {
							if usedHobby[h] {
								continue
							}

							houses[pos] = House{pos + 1, c, n, p, d, h}
							if !checkPartial(houses, pos) {
								continue
							}

							usedColor[c] = true
							usedNat[n] = true
							usedPet[p] = true
							usedDrink[d] = true
							usedHobby[h] = true

							if backtrack(pos + 1) {
								return true
							}

							usedColor[c] = false
							usedNat[n] = false
							usedPet[p] = false
							usedDrink[d] = false
							usedHobby[h] = false
						}
					}
				}
			}
		}
		return false
	}

	backtrack(0)
	if !found {
		return Solution{}
	}
	return result
}

// checkPartial checks every constraint that can already be fully evaluated
// once the house at pos is filled in (same-house constraints, and
// constraints that only look at the already-assigned house to the left).
func checkPartial(houses []House, pos int) bool {
	h := houses[pos]

	// Englishman <-> red house
	if h.Nationality == "Englishman" && h.Color != "red" {
		return false
	}
	if h.Color == "red" && h.Nationality != "Englishman" {
		return false
	}

	// Spaniard <-> dog
	if h.Nationality == "Spaniard" && h.Pet != "dog" {
		return false
	}
	if h.Pet == "dog" && h.Nationality != "Spaniard" {
		return false
	}

	// green house <-> coffee
	if h.Color == "green" && h.Drink != "coffee" {
		return false
	}
	if h.Drink == "coffee" && h.Color != "green" {
		return false
	}

	// Ukrainian <-> tea
	if h.Nationality == "Ukrainian" && h.Drink != "tea" {
		return false
	}
	if h.Drink == "tea" && h.Nationality != "Ukrainian" {
		return false
	}

	// snail <-> dancer
	if h.Pet == "snail" && h.Hobby != "dancer" {
		return false
	}
	if h.Hobby == "dancer" && h.Pet != "snail" {
		return false
	}

	// yellow house <-> painter
	if h.Color == "yellow" && h.Hobby != "paint" {
		return false
	}
	if h.Hobby == "paint" && h.Color != "yellow" {
		return false
	}

	// football <-> orange juice
	if h.Hobby == "football" && h.Drink != "orange" {
		return false
	}
	if h.Drink == "orange" && h.Hobby != "football" {
		return false
	}

	// Japanese <-> chess
	if h.Nationality == "Japanese" && h.Hobby != "chess" {
		return false
	}
	if h.Hobby == "chess" && h.Nationality != "Japanese" {
		return false
	}

	// middle house (index 2) <-> milk
	if pos == 2 && h.Drink != "milk" {
		return false
	}
	if h.Drink == "milk" && pos != 2 {
		return false
	}

	// first house (index 0) <-> Norwegian
	if pos == 0 && h.Nationality != "Norwegian" {
		return false
	}
	if h.Nationality == "Norwegian" && pos != 0 {
		return false
	}

	// green house is immediately right of the ivory house
	if h.Color == "green" {
		if pos == 0 {
			return false
		}
		if houses[pos-1].Color != "ivory" {
			return false
		}
	}

	// Norwegian lives next to the blue house
	if pos > 0 && houses[pos-1].Nationality == "Norwegian" && h.Color != "blue" {
		return false
	}

	return true
}

// verifyFinal checks the two constraints that depend on a neighbor which
// may be on either side, so they can only be checked once every house is
// assigned.
func verifyFinal(houses []House) bool {
	for i, h := range houses {
		if h.Hobby == "reading" {
			ok := false
			if i > 0 && houses[i-1].Pet == "fox" {
				ok = true
			}
			if i < len(houses)-1 && houses[i+1].Pet == "fox" {
				ok = true
			}
			if !ok {
				return false
			}
		}
		if h.Hobby == "paint" {
			ok := false
			if i > 0 && houses[i-1].Pet == "horse" {
				ok = true
			}
			if i < len(houses)-1 && houses[i+1].Pet == "horse" {
				ok = true
			}
			if !ok {
				return false
			}
		}
	}
	return true
}