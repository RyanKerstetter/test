package pokemon

import "fmt"

// Pokemon represents a single Pokemon in battle or in storage.
type Pokemon struct {
	Name 		string
	Level 		int
	HP 			int
	MaxHP 		int
	Attack 		int
	Defense 	int
	SpAttack 	int
	SpDef 		int
	Speed 		int
	Type1 		PokemonType
	Type2 		PokemonType
	HeldItem 	ItemID
}

//BaseStats holds all the species-specific base stats and typings.
type BaseStats struct {
	HP 			int
	Attack 		int
	Defense 	int
	SpAttack 	int
	SpDef 		int
	Speed 		int
	Type1 		PokemonType
	Type2 		PokemonType
}

func NewPokemon(name string, level int, base BaseStats) Pokemon {
	p := Pokemon {
		Name: 	  name,
		Level: 	  level,
		Type1: 	  base.Type1,
		Type2: 	  base.Type2, 
		HeldItem: ItemNone,
	}
	
	p.MaxHP = calcHP(base.HP, level)
	p.HP = p.MaxHP
	p.Attack = calcStat(base.Attack, level)
	p.Defense = calcStat(base.Defense, level)
	p.SpAttack = calcStat(base.SpAttack, level)
	p.SpDef = calcStat(base.SpDef, level)
	p.Speed = calcStat(base.Speed, level)
	return p
}

// Applies the Maximum HP formula.
func calcHP(base, level int) int {
	return (2 * base * level / 100) + level + 10
}

// Applies the Stat Formula.
func calcStat(base, level int) int {
	return (2 * base * level / 100) + 5
}

// Checks if a Pokemon has no HP left.
func (p *Pokemon) IsFainted() bool {
	return p.HP <= 0
}

// Reduces HP by the determined amount. Limits to 0.
func (p *Pokemon) TakeDamage(amount int) {
	p.HP -= amount
	if (p.HP < 0) {
		p.HP = 0
	}
}

// Increases HP by the determined amount. Limits to MaxHP.
func (p *Pokemon) Heal(amount int) {
	p.HP += amount
	if (p.HP > p.MaxHP) {
		p.HP = p.MaxHP
	}
}

// Determines whether a pokemon has the given type
func (p *Pokemon) HasType(t PokemonType) bool {
	return p.Type1 == t || (p.Type2 != TypeNone && p.Type2 == t)
}

// Displays the Pokemon's current status
func (p *Pokemon) Print() {
		fmt.Printf("  %s (Lv.%d)  HP: %d/%d\n",
		p.Name, p.Level, p.HP, p.MaxHP)
	fmt.Printf("    Type   : %s", TypeName(p.Type1))
	if p.Type2 != TypeNone {
		fmt.Printf(" / %s", TypeName(p.Type2))
	}
	fmt.Println()
	fmt.Printf("    Item   : %s\n", ItemName(p.HeldItem))
	fmt.Printf("    ATK/DEF: %d / %d  SpA/SpD: %d / %d  Spe: %d\n",
		p.Attack, p.Defense, p.SpAttack, p.SpDef, p.Speed)
}

// Existing Species
var (
	// Gen 1 - Kanto
	BaseCharizard = BaseStats{
		HP:			78,
		Attack:		84,
		Defense:	78,
		SpAttack:	109,
		SpDef:      85,
		Speed:		100,
		Type1:		TypeFire,
		Type2:		TypeFlying,
	}

	BaseVenusaur = BaseStats{
		HP:			80,
		Attack:		82,
		Defense:	83,
		SpAttack:	100,
		SpDef:     	100,
		Speed:		80,
		Type1:		TypeGrass,
		Type2:		TypePoison,
	}

	BaseBlastoise = BaseStats{
		HP:			79,
		Attack:		83,
		Defense:	100,
		SpAttack:	85,
		SpDef:     	105,
		Speed:		78,
		Type1:		TypeWater,
		Type2:		TypeNone,
	}

	BaseGengar = BaseStats{
		HP:			60,
		Attack:		65,
		Defense:	60,
		SpAttack:	130,
		SpDef:     	75,
		Speed:		110,
		Type1:		TypeGhost,
		Type2:		TypePoison,
	}

	BaseDragonite = BaseStats{
		HP:			91,
		Attack:		134,
		Defense:	95,
		SpAttack:	100,
		SpDef:     	100,
		Speed:		80,
		Type1:		TypeDragon,
		Type2:		TypeFlying,
	}

	BaseGyarados = BaseStats{
		HP:			95,
		Attack:		125,
		Defense:	79,
		SpAttack:	60,
		SpDef:     	100,
		Speed:		81,
		Type1:		TypeWater,
		Type2:		TypeFlying,
	}

	BaseSnorlax = BaseStats{
		HP:			160,
		Attack:		110,
		Defense:	65,
		SpAttack:	65,
		SpDef:     	110,
		Speed:		30,
		Type1:		TypeNormal,
		Type2:		TypeNone,
	}

	// Gen 2 - Johto
	BaseTyphlosion = BaseStats{
		HP:			78,
		Attack:		84,
		Defense:	78,
		SpAttack:	109,
		SpDef:     	85,
		Speed:		100,
		Type1:		TypeFire,
		Type2:		TypeNone,
	}

	BaseMeganium = BaseStats{
		HP:			80,
		Attack:		82,
		Defense:	100,
		SpAttack:	83,
		SpDef:     	100,
		Speed:		80,
		Type1:		TypeGrass,
		Type2:		TypeNone,
	}

	BaseFeraligatr = BaseStats{
		HP:			85,
		Attack:		105,
		Defense:	100,
		SpAttack:	79,
		SpDef:     	83,
		Speed:		78,
		Type1:		TypeWater,
		Type2:		TypeNone,
	}

	// Gen 3 - Hoenn
	BaseBlaziken = BaseStats{
		HP:			80,
		Attack:		120,
		Defense:	70,
		SpAttack:	110,
		SpDef:     	80,
		Speed:		80,
		Type1:		TypeFire,
		Type2:		TypeFighting,
	}

	BaseSceptile = BaseStats{
		HP:			70,
		Attack:		85,
		Defense:	65,
		SpAttack:	105,
		SpDef:     	85,
		Speed:		120,
		Type1:		TypeGrass,
		Type2:		TypeNone,
	}

	BaseSwampert = BaseStats{
		HP:			100,
		Attack:		110,
		Defense:	90,
		SpAttack:	85,
		SpDef:     	90,
		Speed:		60,
		Type1:		TypeWater,
		Type2:		TypeGround,
	}

	// Gen 4 - Sinnoh
	// 76	104	71	104	71	108
	BaseInfernape = BaseStats{
		HP:			76,
		Attack:		104,
		Defense:	71,
		SpAttack:	104,
		SpDef:     	71,
		Speed:		108,
		Type1:		TypeFire,
		Type2:		TypeFighting,
	}

	// 95	109	105	75	85	56
	BaseTorterra = BaseStats{
		
		HP:			95,
		Attack:		109,
		Defense:	105,
		SpAttack:	75,
		SpDef:     	85,
		Speed:		56,
		Type1:		TypeGrass,
		Type2:		TypeGround,
	}

	// 84	86	88	111	101	60
	BaseEmpoleon = BaseStats{
		HP:			84,
		Attack:		86,
		Defense:	88,
		SpAttack:	111,
		SpDef:     	101,
		Speed:		60,
		Type1:		TypeWater,
		Type2:		TypeSteel,
	}

	BaseTogekiss = BaseStats{
		HP:			85,
		Attack:		50,
		Defense:	95,
		SpAttack:	120,
		SpDef:     	115,
		Speed:		80,
		Type1:		TypeFairy,
		Type2:		TypeFlying,
	}

	BaseMamoswine = BaseStats{
		HP:			110,
		Attack:		130,
		Defense:	80,
		SpAttack:	70,
		SpDef:     	60,
		Speed:		80,
		Type1:		TypeIce,
		Type2:		TypeGround,
	}

	BaseLucario = BaseStats{
		HP:			70,
		Attack:		110,
		Defense:	70,
		SpAttack:	115,
		SpDef:     	70,
		Speed:		90,
		Type1:		TypeFighting,
		Type2:		TypeSteel,
	}

	BaseElectivire = BaseStats{
		HP:			75,
		Attack:		123,
		Defense:	67,
		SpAttack:	95,
		SpDef:     	85,
		Speed:		95,
		Type1:		TypeElectric,
		Type2:		TypeNone,
	}

	// Gen 6 - Kalos
	// 75 69	72	114	100	104
 	BaseDelphox = BaseStats{
		HP:			75,
		Attack:		69,
		Defense:	72,
		SpAttack:	114,
		SpDef:     	100,
		Speed:		104,
		Type1:		TypeFire,
		Type2:		TypePsychic,
	}

	// 88	107	122	74	75	64
	BaseChesnaught = BaseStats{
		HP:			88,
		Attack:		107,
		Defense:	122,
		SpAttack:	74,
		SpDef:     	75,
		Speed:		64,
		Type1:		TypeGrass,
		Type2:		TypeFighting,
	}

	// 72	95	67	103	71	122
	BaseGreninja = BaseStats{
		HP:			72,
		Attack:		95,
		Defense:	67,
		SpAttack:	103,
		SpDef:     	71,
		Speed:		122,
		Type1:		TypeWater,
		Type2:		TypeDark,
	}

	BaseHawlucha = BaseStats{
		HP:			78,
		Attack:		92,
		Defense:	75,
		SpAttack:	74,
		SpDef:     	63,
		Speed:		118,
		Type1:		TypeFighting,
		Type2:		TypeFlying,
	}

	// Gen 7 - Alola
	// 95	115	90	80	90	60
	BaseIncineroar = BaseStats{
		HP:			95,
		Attack:		115,
		Defense:	90,
		SpAttack:	80,
		SpDef:     	90,
		Speed:		60,
		Type1:		TypeFire,
		Type2:		TypeDark,
	}

	// 78	107	75	100	100	70
	BaseDecidueye = BaseStats{
		HP:			78,
		Attack:		107,
		Defense:	75,
		SpAttack:	100,
		SpDef:     	100,
		Speed:		70,
		Type1:		TypeGhost,
		Type2:		TypeGrass,
	}

	// 80	74	74	126	116	60	
	BasePrimarina = BaseStats{
		HP:			80,
		Attack:		74,
		Defense:	74,
		SpAttack:	126,
		SpDef:     	116,
		Speed:		60,
		Type1:		TypeWater,
		Type2:		TypeFairy,
	}

	BaseNihilego = BaseStats{
		HP:			109,
		Attack:		53,
		Defense:	47,
		SpAttack:	127,
		SpDef:     	131,
		Speed:		103,
		Type1:		TypeRock,
		Type2:		TypePoison,
	}
)





