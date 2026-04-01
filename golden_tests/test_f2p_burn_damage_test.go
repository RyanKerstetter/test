package golden_tests

import (
	"testing"
	"pokemon"
)

func TestF2P_BurnDamageTest(t *testing.T) {
	attacker := pokemon.NewPokemon("Incineroar", 50, pokemon.BaseIncineroar)
	target := pokemon.NewPokemon("Snorlax", 50, pokemon.BaseSnorlax)

	// Apply the Burn status condition to Snorlax
	target.ApplyStatus(pokemon.StatusBurn)

	if (target.Status != pokemon.StatusBurn) {
		t.Fatalf("Expected Burn to be inflicted on Snorlax. Status: %v", target.Status)
	}

	expectedPerTurn := target.MaxHP / 16
	
	if (expectedPerTurn < 1) {
		expectedPerTurn = 1
	}

	for turn := 1; turn <= 5; turn++ {
		hpBefore := target.HP
		move1 := &pokemon.BattleAction{ User: &attacker, Move: pokemon.MoveSplash}
		move2 := &pokemon.BattleAction{ User: &target, Move: pokemon.MoveSplash}

		pokemon.ExecuteTurn(move1, move2)

		burnDamage := hpBefore - target.HP

		if (burnDamage < expectedPerTurn - 1 || burnDamage > expectedPerTurn + 1) {
			t.Errorf("Turn %d: Burn Damage was %d. We expected %d. (Max HP = %d)",
					 turn, burnDamage, expectedPerTurn, target.MaxHP)
		}
	}

	// Burn should be cleared after 5 turns.
	if (target.Status == pokemon.StatusBurn) {
		t.Errorf("Burn should be cleared after 5 turns. Status Burn still active.")
	}

	// Verifies that a Fainted Pokemon does not take further burn damage.
	fainted := pokemon.NewPokemon("Snorlax", 50, pokemon.BaseSnorlax)
	
	fainted.ApplyStatus(pokemon.StatusBurn)
	fainted.HP = 0

	move3 := &pokemon.BattleAction{ User: &attacker, Move: pokemon.MoveSplash}
	move4 := &pokemon.BattleAction{ User: &fainted, Move: pokemon.MoveSplash}
	pokemon.ExecuteTurn(move3, move4)

	if (fainted.HP != 0) {
		t.Errorf("Fainted pokemon should not take further Burn damage. HP was changed to %d."
	             , fainted.HP)
	}

	// Verifies that Fire Types are immune to Burn
	fireType := pokemon.NewPokemon("Charizard", 50, pokemon.BaseCharizard)
	fireType.ApplyStatus(pokemon.StatusBurn)
	if fireType.Status == pokemon.StatusBurn {
		t.Errorf("Fire Types should be immune to Burn, "+
			"but StatusBurn was applied to Charizard.")
	}
}

