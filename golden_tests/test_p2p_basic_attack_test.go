package golden_tests
import (
	"testing"
	"pokemon"
)

func TestP2P_BasicDamageCalculation(t *testing.T) {
	// Neutral Physical Damage Test
	// Incineroar (Fire/Dark) uses Earthquake (Ground) on Blastoise (Water)
	// This means no Type Effectiveness, Resistance, or STAB are in play.
	incineroar := pokemon.NewPokemon("Incineroar", 50, pokemon.BaseIncineroar)
	blastoise := pokemon.NewPokemon("Blastoise", 50, pokemon.BaseBlastoise)

	damage := pokemon.CalculateDamage(&incineroar, pokemon.MoveEarthquake, &blastoise)
	if (damage <= 0) {
		t.Errorf("Neutral Physical Damage should be greater than 0 (We got %d)", damage)
	}

	// HP Should reduce correctly after damage is inflicted
	hpBefore := blastoise.HP
	blastoise.TakeDamage(damage)
	if (blastoise.HP != hpBefore - damage) {
		t.Errorf("Blastoise should have %d HP after Incineroar's turn. Blastoise has %d HP", hpBefore - damage, blastoise.HP)
	}

	// Testing Immunity
	// Normal Type is completely immune to ghost types
	// Snorlax (Normal) is attacked by a Shadow Ball (Ghost) from Gengar (Ghost/Poison)
	gengar := pokemon.NewPokemon("Gengar", 50, pokemon.BaseGengar)
	snorlax := pokemon.NewPokemon("Snorlax", 50, pokemon.BaseSnorlax)

	immunityDamage := pokemon.CalculateDamage(&gengar, pokemon.MoveShadowBall, &snorlax)
	if (immunityDamage != 0) {
		t.Errorf("Normal Types are immune to Ghost Type Attacks. Snorlax should have stayed at " +
				 "max HP. Instead Snorlax took %d damage.", immunityDamage)
	}

	// Testing Base Power 
	// Same Attacker, Target, and Type. 
	// Hydro Pump (110) must deal more damage than Water Gun (40).
	greninja := pokemon.NewPokemon("Greninja", 50, pokemon.BaseGreninja)
	blastoiseA := pokemon.NewPokemon("Blastoise", 50, pokemon.BaseBlastoise)
	blastoiseB := pokemon.NewPokemon("Blastoise", 50, pokemon.BaseBlastoise)

	damageHydroPump := pokemon.CalculateDamage(&greninja, pokemon.MoveHydroPump, &blastoiseA)
	damageWaterGun := pokemon.CalculateDamage(&greninja, pokemon.MoveWaterGun, &blastoiseB)

	if (damageHydroPump <= damageWaterGun) {
		t.Errorf("Hydro Pump (110) should deal more damage than Water Gun (40). " + 
				 "Instead, Hydro Pump did %d damage and Water Gun did %d damage", 
				 damageHydroPump, damageWaterGun)
	}

	// Testing HP Limiting to 0
	decidueye := pokemon.NewPokemon("Decidueye", 50, pokemon.BaseDecidueye)
	decidueye.HP = 1
	decidueye.TakeDamage(50)
	if (!decidueye.IsFainted()) {
		t.Error("Decidueye took lethal demage and should have fainted.")
	}

	if (decidueye.HP != 0) {
		t.Errorf("Decidueye's HP should not go lower than 0. Instead it is at %d", decidueye.HP)
	}
}