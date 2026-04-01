package golden_tests
import (
	"testing"
	"pokemon"
)

func TestF2P_STABBonus(t *testing.T) {
	blastoise := pokemon.NewPokemon("Blastoise", 50, pokemon.BaseBlastoise)
	typhlosion := pokemon.NewPokemon("Typhlosion", 50, pokemon.BaseTyphlosion)

	// Type 1 STAB Check
	// Flamethrower and Surf have the same power. 
	// Blastoise resists both (Water takes 0.5x damage from Fire and Water type moves)
	// Therefore, STAB should be the only difference between the two moves.
	withSTAB := pokemon.CalculateDamage(&typhlosion, pokemon.MoveFlamethrower, &blastoise)
	withoutSTAB := pokemon.CalculateDamage(&typhlosion, pokemon.MoveSurf, &blastoise)

	expectedSTAB := int(float64(withoutSTAB) * 1.5)
	if (withSTAB < expectedSTAB - 1 || withSTAB > expectedSTAB + 1) {
		t.Errorf("Type1 STAB dealt %d, when we expected %d (1.5x of non-STAB %d)",
			withSTAB, expectedSTAB, withoutSTAB)
	}

	// Type 2 STAB Check
	// Brave Bird and Earthquake have similar power (120 VS. 100)
	// If Charizard uses both, Brave Bird should have a minimum of 1.5x additional damage
	// Factoring in STAB and the power difference, this should be around a 1.6x ratio.
	charizard := pokemon.NewPokemon("Charizard", 50, pokemon.BaseCharizard)
	snorlaxA := pokemon.NewPokemon("Snorlax", 50, pokemon.BaseSnorlax)
	snorlaxB := pokemon.NewPokemon("Snorlax", 50, pokemon.BaseSnorlax)

	braveBirdDamage := pokemon.CalculateDamage(&charizard, pokemon.MoveBraveBird, &snorlaxA)
	earthquakeDamage := pokemon.CalculateDamage(&charizard, pokemon.MoveEarthquake, &snorlaxB)

	ratio := float64(braveBirdDamage) / float64(earthquakeDamage)
	if (ratio < 1.6) {
		t.Errorf("Type2 STAB: Brave Bird / Earthquake Ratio was %.2f, we expected it to be >=1.6." + 
				 "This is due to Charizard getting 1.5x from STAB and the additional damage from " +
				 "Brave Bird having more power than Earthquake.", ratio)
	}

}