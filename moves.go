package pokemon

// Move Category determines how the damage is applied in damage calculation(s).
// Physical   - Uses the Attackers Attack and the Defenders Defense
// Special    - Uses the Attackers Special Attack and the Defenders Special Defense
type MoveCategory int

// Statuses (Effected by type multiplier)
// Burn 	 - Deals 1/16th Maximum HP of damage at the end of each turn. Lasts 5 Turns
// Freeze 	 - Pokemon is unable to make a move. Lasts 2 turns
// Paralysis - Pokemon has a 25% chance to not use it's selected move. Halves the Pokemon's Speed. Lasts 3 turns.
// Poison 	 - Deals 1/16th Maximum HP of damage at the end of each turn. Lasts 6 Turns
// Confusion - Pokemon has a 1/3 chance to attack itself with the selected move instead of the target. Lasts 3 turns.

const (
	CategoryPhysical MoveCategory = iota
	CategorySpecial
)

// Move represents a Pokemon Move
type Move struct {
	// Power 	- Base Power
	// Accuracy - Hit Chance 0-100
	// PP 		- Number of uses
	// Priority - Higher values move first. Draws are determined by Speed. 
	//          - Ranges from -7 to +5. 
	Name 	 	string
	Type 	 	PokemonType
	Power 	 	int
	Accuracy 	int
	PP 		 	int
	Category 	MoveCategory
	Priority 	int
}

// A set covering several moves. Used by Demo_Populate and other tests. 
var (
	// Physical Moves
	// - - - Normal - - -
	// 30% Chance of inflicting Paralysis on Target
	MoveBodySlam = Move{
		Name: 	  	"Body Slam",
		Type: 	  	TypeNormal,
		Power: 	  	85,
		Accuracy: 	100,
		PP: 	  	15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// 1/3 Damage Recoil to Attacker
	MoveDoubleEdge = Move{
		Name: 		"Double-Edge", 
		Type: 		TypeNormal,
		Power: 		120,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	MoveExtremeSpeed = Move{
		Name: 		"Extreme Speed", 
		Type: 		TypeNormal,
		Power: 		80,
		Accuracy: 	100,
		PP: 		5,
		Category: 	CategoryPhysical,
		Priority: 	2,
	}

	// - - - Fire - - -
	// 10% Chance of inflicting Burn on the target
	MoveFirePunch = Move{
		Name: 		"Fire Punch", 
		Type: 		TypeFire,
		Power: 		75,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// 10% Chance of inflicting Burn on the Target
	// 1/3 Damage Recoil to Attacker
	MoveFlareBlitz = Move{
		Name: 		"Flare Blitz", 
		Type: 		TypeFire,
		Power: 		120,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Water - - -
	// 20% Chance of causing Target to Flinch
	MoveWaterfall = Move{
		Name: 		"Waterfall", 
		Type: 		TypeWater,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	MoveAquaJet = Move{
		Name: 		"Aqua Jet", 
		Type: 		TypeWater,
		Power: 		40,
		Accuracy: 	100,
		PP: 		20,
		Category: 	CategoryPhysical,
		Priority: 	1,
	}

	MoveCrabhammer = Move{
		Name: 		"Crabhammer", 
		Type: 		TypeWater,
		Power: 		100,
		Accuracy: 	90,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Electric - - -
	// 1/4 Damage Recoil to Attacker
	MoveWildCharge = Move{
		Name: 		"Wild Charge", 
		Type: 		TypeElectric,
		Power: 		90,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,	
	}

	// 10% Chance of inflicting Paralysis on Target
	MoveThunderPunch = Move{
		Name: 		"Thunder Punch", 
		Type: 		TypeElectric,
		Power: 		75,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,	
	}

	// - - - Grass - - -
	// 1/3 Damage Recoil to Attacker
	MoveWoodHammer = Move{
		Name: 		"Wood Hammer", 
		Type: 		TypeGrass,
		Power: 		120,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	MoveSeedBomb = Move{
		Name: 		"Seed Bomb", 
		Type: 		TypeGrass,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Ice - - -
	// 10% Chance of inflicting Freeze on Target
	MoveIcePunch = Move{
		Name: 		"Ice Punch", 
		Type: 		TypeIce,
		Power: 		75,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	MoveIceShard = Move{
		Name: 		"Ice Shard", 
		Type: 		TypeIce,
		Power: 		40,
		Accuracy: 	100,
		PP: 		30,
		Category: 	CategoryPhysical,
		Priority: 	1,
	}

	// - - - Fighting - - -
	// Lowers Attacker's Defense and Special Defense by One Stage 
	MoveCloseCombat = Move{
		Name: 		"Close Combat", 
		Type: 		TypeFighting,
		Power: 		120,
		Accuracy: 	100,
		PP: 		5,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	MoveMachPunch = Move{
		Name: 		"Mach Punch", 
		Type: 		TypeFighting,
		Power: 		40,
		Accuracy: 	100,
		PP: 		30,
		Category: 	CategoryPhysical,
		Priority: 	1,
	}

	// Lowers Attacker's Attack and Defense by One Stage 
	MoveSuperpower = Move{
		Name: 		"Superpower", 
		Type: 		TypeFighting,
		Power: 		120,
		Accuracy: 	100,
		PP: 		5,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Poison - - -
	// 30% Chance of inflicting Poison on Target
	MovePoisonJab = Move{
		Name: 		"Poison Jab", 
		Type: 		TypePoison,
		Power: 		80,
		Accuracy: 	100,
		PP: 		20,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// 30% Chance of inflicting Poison on Target
	MoveGunkShot = Move{
		Name: 		"Gunk Shot", 
		Type: 		TypePoison,
		Power: 		120,
		Accuracy: 	80,
		PP: 		5,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Ground - - -
	MoveEarthquake = Move{
		Name: 		"Earthquake", 
		Type: 		TypeGround,
		Power: 		100,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}	

	MoveHighHorsepower = Move{
		Name: 		"High Horsepower", 
		Type: 		TypeGround,
		Power: 		95,
		Accuracy: 	95,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Flying - - -
	// 1/3 Damage Recoil to Attacker
	MoveBraveBird = Move{
		Name: 		"Brave Bird", 
		Type: 		TypeFlying,
		Power: 		120,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}	

	// Damage is doubled if No held item when used
	MoveAcrobatics = Move{
		Name: 		"Acrobatics", 
		Type: 		TypeFlying,
		Power: 		55,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}	

	// - - - Psychic - - -
	// 20% Chance of causing Target to Flinch
	MoveZenHeadbutt = Move{
		Name: 		"Zen Headbutt", 
		Type: 		TypePsychic,
		Power: 		80,
		Accuracy: 	90,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Bug - - -
	MoveXScissor = Move{
		Name: 		"X-Scissor", 
		Type: 		TypeBug,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// Heals the attacker for up to 1/2 Damage.
	MoveLeechLife = Move{
		Name: 		"Leech Life", 
		Type: 		TypeBug,
		Power: 		80,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Rock - - -
	// 20% Chance of causing Target to Flinch
	MoveRockSlide = Move{
		Name: 		"Rock Slide", 
		Type: 		TypeRock,
		Power: 		75,
		Accuracy: 	90,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// Increased Critical Hit Ratio
	MoveStoneEdge = Move{
		Name: 		"Stone Edge", 
		Type: 		TypeRock,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Ghost - - -
	MoveShadowSneak = Move{
		Name: 		"Shadow Sneak", 
		Type: 		TypeGhost,
		Power: 		40,
		Accuracy: 	100,
		PP: 		30,
		Category: 	CategoryPhysical,
		Priority: 	1,
	}

	// Increased Critical Hit Ratio
	MoveShadowClaw = Move{
		Name: 		"Shadow Claw", 
		Type: 		TypeGhost,
		Power: 		70,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Dragon - - -
	// Inflicts Damage for 2-3 turns. No other moves can be used during this.
	// Inflicts Attacker with Confusion.
	MoveOutrage = Move{
		Name: 		"Outrage", 
		Type: 		TypeDragon,
		Power: 		120,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	MoveDragonClaw = Move{
		Name: 		"Dragon Claw", 
		Type: 		TypeDragon,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Dark - - -
	// 20% Chance to lower Target's Defense by One Stage 
	MoveCrunch = Move{
		Name: 		"Crunch", 
		Type: 		TypeDark,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// Removes the Target's held item if it has one.
	MoveKnockoff = Move{
		Name: 		"Knock Off", 
		Type: 		TypeDark,
		Power: 		65,
		Accuracy: 	100,
		PP: 		20,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}

	// - - - Steel - - -
	// 30% Chance of causing Target to Flinch
	MoveIronHead = Move{
		Name: 		"Iron Head", 
		Type: 		TypeSteel,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}	

	MoveBulletPunch = Move{
		Name: 		"Bullet Punch", 
		Type: 		TypeSteel,
		Power: 		40,
		Accuracy: 	100,
		PP: 		30,
		Category: 	CategoryPhysical,
		Priority: 	1,
	}	

	// - - - Fairy - - -
	// 10% Chance to lower Target's Attack by One Stage 
	MovePlayRough = Move{
		Name: 		"Play Rough", 
		Type: 		TypeFairy,
		Power: 		90,
		Accuracy: 	90,
		PP: 		10,
		Category: 	CategoryPhysical,
		Priority: 	0,
	}
	
	// ===== Special Moves =====
	// - - - Normal - - -
		MoveHyperVoice = Move{
		Name: 		"Hyper Voice", 
		Type: 		TypeNormal,
		Power: 		90,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 20% Chance to inflict Target with Freeze, Burn, or Paralysis.
	MoveTriAttack = Move{
		Name: 		"Tri Attack", 
		Type: 		TypeNormal,
		Power: 		80,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Fire - - -
	// 10% Chance to inflict Target with Freeze
	MoveFlamethrower = Move{
		Name: 		"Flamethrower", 
		Type: 		TypeFire,
		Power: 		90,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 30% Chance to inflict Target with Freeze
	MoveFireBlast = Move{
		Name: 		"Fire Blast", 
		Type: 		TypeFire,
		Power: 		120,
		Accuracy: 	85,
		PP: 		5,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 10% Chance to inflict Target with Burn
	MoveHeatWave = Move{
		Name: 		"Heat Wave", 
		Type: 		TypeFire,
		Power: 		95,
		Accuracy: 	90,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Water - - -
	MoveSurf = Move{
		Name: 		"Surf", 
		Type: 		TypeWater,
		Power: 		90,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	MoveHydroPump = Move{
		Name: 		"Hydro Pump", 
		Type: 		TypeWater,
		Power: 		110,
		Accuracy: 	80,
		PP: 		5,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	MoveWaterGun = Move{
		Name: 		"Water Gun", 
		Type: 		TypeWater,
		Power: 		40,
		Accuracy: 	100,
		PP: 		25,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Electric - - -
	// 10% Chance of inflicting Paralysis on Target
	MoveThunderbolt = Move{
		Name: 		"Thunderbolt", 
		Type: 		TypeElectric,
		Power: 		90,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 10% Chance of inflicting Paralysis on Target
	MoveThunder = Move{
		Name: 		"Thunder", 
		Type: 		TypeElectric,
		Power: 		110,
		Accuracy: 	70,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Grass - - -
	// 10% Chance to lower Target's Special Defense by One Stage 
	MoveEnergyBall = Move{
		Name: 		"Energy Ball", 
		Type: 		TypeGrass,
		Power: 		90,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// Lowers Attacker's Special Attack by Two Stages 
	MoveLeafStorm = Move{
		Name: 		"Leaf Storm", 
		Type: 		TypeGrass,
		Power: 		130,
		Accuracy: 	90,
		PP: 		5,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Ice - - -
	// 10% Chance to inflict Target with Freeze
	MoveIceBeam = Move{
		Name: 		"Ice Beam", 
		Type: 		TypeIce,
		Power: 		90,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 10% Chance to inflict Target with Freeze
	MoveBlizzard = Move{
		Name: 		"Blizzard", 
		Type: 		TypeIce,
		Power: 		110,
		Accuracy: 	70,
		PP: 		5,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Fighting - - -
	// Always Hits. Bypasses Accuracy Checks.
	MoveAuraSphere = Move{
		Name: 		"Aura Sphere", 
		Type: 		TypeFighting,
		Power: 		80,
		Accuracy: 	100,
		PP: 		20,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 10% Chance to lower Target's Special Defense by One Stage 
	MoveFocusBlast = Move{
		Name: 		"Focus Blast", 
		Type: 		TypeFighting,
		Power: 		120,
		Accuracy: 	70,
		PP: 		5,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Poison - - -
	// 30% Chance to inflict Target with Poison
	MoveSludge = Move{
		Name: 		"Sludge", 
		Type: 		TypePoison,
		Power: 		65,
		Accuracy: 	100,
		PP: 		20,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 10% Chance to inflict Target with Poison
	MoveSludgeWave = Move{
		Name: 		"Sludge Wave", 
		Type: 		TypePoison,
		Power: 		95,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Ground - - -
	// 10% Chance to lower Target's Special Defense by One Stage 
	MoveEarthPower = Move{
		Name: 		"Earth Power", 
		Type: 		TypeGround,
		Power: 		90,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Flying - - -
	// 30% Chance of causing Target to Flinch
	MoveAirSlash = Move{
		Name: 		"Air Slash", 
		Type: 		TypeFlying,
		Power: 		75,
		Accuracy: 	95,
		PP: 		15,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 30% Chance to inflict Target with Confusion.
	MoveHurricane = Move{
		Name: 		"Hurricane", 
		Type: 		TypeFlying,
		Power: 		110,
		Accuracy: 	70,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Psychic - - -
	// 10% Chance to lower Target's Special Defense by One Stage 
	MovePsychic = Move{
		Name: 		"Psychic", 
		Type: 		TypePsychic,
		Power: 		90,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// Raises Attacker's Special Attack and Special Defense by One Stage 
	MoveCalmMind = Move{
		Name: 		"Calm Mind", 
		Type: 		TypePsychic,
		Power: 		0,
		Accuracy: 	100,
		PP: 		20,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Bug - - -
	// 10% Chance to lower Target's Special Defense by One Stage 
	MoveBugBuzz = Move{
		Name: 		"Bug Buzz", 
		Type: 		TypeBug,
		Power: 		90,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Rock - - -
	MovePowerGem = Move{
		Name: 		"Power Gem", 
		Type: 		TypeRock,
		Power: 		80,
		Accuracy: 	100,
		PP: 		20,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Ghost - - -
	// 20% Chance to lower Target's Special Defense by One Stage 
	MoveShadowBall = Move{
		Name: 		"Shadow Ball", 
		Type: 		TypeGhost,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// Doubles Power if Target has status condititon
	MoveHex = Move{
		Name: 		"Hex", 
		Type: 		TypeGhost,
		Power: 		65,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Dragon - - -
	MoveDragonPulse = Move{
		Name: 		"Dragon Pulse", 
		Type: 		TypeDragon,
		Power: 		85,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// Lowers Attacker's Special Attack by Two Stages 
	MoveDracoMeteor = Move{
		Name: 		"Draco Meteor", 
		Type: 		TypeDragon,
		Power: 		130,
		Accuracy: 	90,
		PP: 		5,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Dark - - -
	// 20% Chance of causing Target to Flinch
	MoveDarkPulse = Move{
		Name: 		"Dark Pulse", 
		Type: 		TypeDark,
		Power: 		80,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// 40% Chance to lower Target's Accuracy by One Stage
	MoveNightDaze = Move{
		Name: 		"Night Daze", 
		Type: 		TypeDark,
		Power: 		85,
		Accuracy: 	95,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Steel - - -
	// 10% Chance to lower Target's Special Defense by One Stage 
	MoveFlashCannon = Move{
		Name: 		"Flash Cannon", 
		Type: 		TypeSteel,
		Power: 		80,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	// - - - Fairy - - -
	// 10% Chance to lower Target's Special Attack by One Stage 
	MoveMoonblast = Move{
		Name: 		"Moonblast", 
		Type: 		TypeFairy,
		Power: 		95,
		Accuracy: 	100,
		PP: 		15,
		Category: 	CategorySpecial,
		Priority: 	0,
	}

	MoveDazzlingGleam = Move{
		Name: 		"Dazzling Gleam", 
		Type: 		TypeFairy,
		Power: 		80,
		Accuracy: 	100,
		PP: 		10,
		Category: 	CategorySpecial,
		Priority: 	0,
	}
)

// Checks whether a move is physical or special.
func (m Move) IsPhysical() bool { return m.Category == CategoryPhysical }

func (m Move) IsSpecial() bool { return m.Category == CategorySpecial }


