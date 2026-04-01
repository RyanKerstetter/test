package pokemon

type PokemonType int

const (
	TypeNone PokemonType = iota
	TypeNormal
	TypeFire
	TypeWater
	TypeElectric
	TypeGrass
	TypeIce
	TypeFighting
	TypePoison
	TypeGround
	TypeFlying
	TypePsychic
	TypeBug
	TypeRock
	TypeGhost
	TypeDragon
	TypeDark
	TypeSteel
	TypeFairy
	numTypes // Sentinel
)

var typeNames = [numTypes]string{
	TypeNone:     "None",
	TypeNormal:   "Normal",
	TypeFire:     "Fire",
	TypeWater:    "Water",
	TypeElectric: "Electric",
	TypeGrass:    "Grass",
	TypeIce:      "Ice",
	TypeFighting: "Fighting",
	TypePoison:   "Poison",
	TypeGround:   "Ground",
	TypeFlying:   "Flying",
	TypePsychic:  "Psychic",
	TypeBug:      "Bug",
	TypeRock:     "Rock",
	TypeGhost:    "Ghost",
	TypeDragon:   "Dragon",
	TypeDark:     "Dark",
	TypeSteel:    "Steel",
	TypeFairy:    "Fairy",
}

// TypeName returns the display name 
func TypeName(t PokemonType) string {
	if t < 0 || t >= numTypes {
		return "Unknown"
	}

	return typeNames[t]
}

// Type Effectiveness Chart - [Attacker][Defender] = Multiplier
var typeChart [numTypes][numTypes]float64

func init() {
	// Default multiplier (1.0)
	for a:= PokemonType(0); a < numTypes; a++ {
		for d := PokemonType(0); d < numTypes; d++ {
			typeChart[a][d] = 1.0
		}
	}

	// Type - Status Condition Effect
	// Normal
	typeChart[TypeNormal][TypeRock] = 0.5
	typeChart[TypeNormal][TypeGhost] = 0.0
	typeChart[TypeNormal][TypeSteel] = 0.5

	// Fire - Immune to Burn
	typeChart[TypeFire][TypeFire] = 0.5
	typeChart[TypeFire][TypeWater] = 0.5
	typeChart[TypeFire][TypeGrass] = 2.0
	typeChart[TypeFire][TypeIce] = 2.0
	typeChart[TypeFire][TypeBug] = 2.0
	typeChart[TypeFire][TypeRock] = 0.5
	typeChart[TypeFire][TypeDragon] = 0.5
	typeChart[TypeFire][TypeSteel] = 2.0

	// Water
	typeChart[TypeWater][TypeFire] = 2.0
	typeChart[TypeWater][TypeWater] = 0.5
	typeChart[TypeWater][TypeGrass] = 0.5
	typeChart[TypeWater][TypeGround] = 2.0
	typeChart[TypeWater][TypeRock] = 2.0
	typeChart[TypeWater][TypeDragon] = 0.5

	// Electric - Immune to Paralysis
	typeChart[TypeElectric][TypeWater] = 2.0
	typeChart[TypeElectric][TypeElectric] = 0.5
	typeChart[TypeElectric][TypeGrass] = 0.5
	typeChart[TypeElectric][TypeGround] = 0.0
	typeChart[TypeElectric][TypeFlying] = 2.0
	typeChart[TypeElectric][TypeDragon] = 0.5

	// Grass
	typeChart[TypeGrass][TypeFire] = 0.5
	typeChart[TypeGrass][TypeWater] = 2.0
	typeChart[TypeGrass][TypeGrass] = 0.5
	typeChart[TypeGrass][TypePoison] = 0.5
	typeChart[TypeGrass][TypeGround] = 2.0
	typeChart[TypeGrass][TypeFlying] = 0.5
	typeChart[TypeGrass][TypeBug] = 0.5
	typeChart[TypeGrass][TypeRock] = 2.0
	typeChart[TypeGrass][TypeDragon] = 0.5
	typeChart[TypeGrass][TypeSteel] = 0.5

	// Ice - Immune to Freeze
	typeChart[TypeIce][TypeFire] = 0.5
	typeChart[TypeIce][TypeWater] = 0.5
	typeChart[TypeIce][TypeGrass] = 2.0
	typeChart[TypeIce][TypeIce] = 0.5
	typeChart[TypeIce][TypeGround] = 2.0
	typeChart[TypeIce][TypeFlying] = 2.0
	typeChart[TypeIce][TypeDragon] = 2.0
	typeChart[TypeIce][TypeSteel] = 0.5

	// Fighting
	typeChart[TypeFighting][TypeNormal] = 2.0
	typeChart[TypeFighting][TypeIce] = 2.0
	typeChart[TypeFighting][TypePoison] = 0.5
	typeChart[TypeFighting][TypeFlying] = 0.5
	typeChart[TypeFighting][TypePsychic] = 0.5
	typeChart[TypeFighting][TypeBug] = 0.5
	typeChart[TypeFighting][TypeRock] = 2.0
	typeChart[TypeFighting][TypeGhost] = 0.0
	typeChart[TypeFighting][TypeDark] = 2.0
	typeChart[TypeFighting][TypeSteel] = 2.0
	typeChart[TypeFighting][TypeFairy] = 0.5

	// Poison - Immune to Poison
	typeChart[TypePoison][TypeGrass] = 2.0
	typeChart[TypePoison][TypePoison] = 0.5
	typeChart[TypePoison][TypeGround] = 0.5
	typeChart[TypePoison][TypeRock] = 0.5
	typeChart[TypePoison][TypeGhost] = 0.5
	typeChart[TypePoison][TypeSteel] = 0.0
	typeChart[TypePoison][TypeFairy] = 2.0

	// Ground - Immune to Paralysis
	typeChart[TypeGround][TypeFire] = 2.0
	typeChart[TypeGround][TypeElectric] = 2.0
	typeChart[TypeGround][TypeGrass] = 0.5
	typeChart[TypeGround][TypePoison] = 2.0
	typeChart[TypeGround][TypeFlying] = 0.0
	typeChart[TypeGround][TypeBug] = 0.5
	typeChart[TypeGround][TypeRock] = 2.0
	typeChart[TypeGround][TypeSteel] = 2.0

	// Flying
	typeChart[TypeFlying][TypeElectric] = 0.5
	typeChart[TypeFlying][TypeGrass] = 2.0
	typeChart[TypeFlying][TypeFighting] = 2.0
	typeChart[TypeFlying][TypeBug] = 2.0
	typeChart[TypeFlying][TypeRock] = 0.5
	typeChart[TypeFlying][TypeSteel] = 0.5

	// Psychic
	typeChart[TypePsychic][TypeFighting] = 2.0
	typeChart[TypePsychic][TypePoison] = 2.0
	typeChart[TypePsychic][TypePsychic] = 0.5
	typeChart[TypePsychic][TypeDark] = 0.0
	typeChart[TypePsychic][TypeSteel] = 0.5

	// Bug
	typeChart[TypeBug][TypeFire] = 0.5
	typeChart[TypeBug][TypeGrass] = 2.0
	typeChart[TypeBug][TypeFighting] = 0.5
	typeChart[TypeBug][TypePoison] = 0.5
	typeChart[TypeBug][TypeFlying] = 0.5
	typeChart[TypeBug][TypePsychic] = 2.0
	typeChart[TypeBug][TypeGhost] = 0.5
	typeChart[TypeBug][TypeDark] = 2.0
	typeChart[TypeBug][TypeSteel] = 0.5
	typeChart[TypeBug][TypeFairy] = 0.5

	// Rock
	typeChart[TypeRock][TypeFire] = 2.0
	typeChart[TypeRock][TypeIce] = 2.0
	typeChart[TypeRock][TypeFighting] = 0.5
	typeChart[TypeRock][TypeGround] = 0.5
	typeChart[TypeRock][TypeFlying] = 2.0
	typeChart[TypeRock][TypeBug] = 2.0
	typeChart[TypeRock][TypeSteel] = 0.5

	// Ghost - Immune to Poison
	typeChart[TypeGhost][TypeNormal] = 0.0
	typeChart[TypeGhost][TypePsychic] = 2.0
	typeChart[TypeGhost][TypeGhost] = 2.0
	typeChart[TypeGhost][TypeDark] = 0.5

	// Dragon
	typeChart[TypeDragon][TypeDragon] = 2.0
	typeChart[TypeDragon][TypeSteel] = 0.5
	typeChart[TypeDragon][TypeFairy] = 0.0

	// Dark
	typeChart[TypeDark][TypeFighting] = 0.5
	typeChart[TypeDark][TypePsychic] = 2.0
	typeChart[TypeDark][TypeGhost] = 2.0
	typeChart[TypeDark][TypeDark] = 0.5
	typeChart[TypeDark][TypeFairy] = 0.5

	// Steel - Immune to Poison
	typeChart[TypeSteel][TypeFire] = 0.5
	typeChart[TypeSteel][TypeWater] = 0.5
	typeChart[TypeSteel][TypeElectric] = 0.5
	typeChart[TypeSteel][TypeIce] = 2.0
	typeChart[TypeSteel][TypeRock] = 2.0
	typeChart[TypeSteel][TypeSteel] = 0.5
	typeChart[TypeSteel][TypeFairy] = 2.0

	// Fairy
	typeChart[TypeFairy][TypeFire] = 0.5
	typeChart[TypeFairy][TypeFighting] = 2.0
	typeChart[TypeFairy][TypePoison] = 0.5
	typeChart[TypeFairy][TypeDragon] = 2.0
	typeChart[TypeFairy][TypeDark] = 2.0
	typeChart[TypeFairy][TypeSteel] = 0.5
}

// Type Effectiveness chart returns the multiplier for a move
// of type attacker hitting a type defender.

func TypeEffectiveness(attacker, defender PokemonType) float64 {
	if attacker < 0 || attacker >= numTypes || 
		defender < 0 || defender >= numTypes {
		return 1.0 // Default to neutral if invalid types
	}

	return typeChart[attacker][defender]
}