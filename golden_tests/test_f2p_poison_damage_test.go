package golden_tests

import (
	"testing"
	"pokemon"
)

func TestF2P_PoisonDamageTest(t *testing.T) {
	attacker := pokemon.NewPokemon("Venusaur", 50, pokemon.BaseVenusaur)
	target := pokemon.NewPokemon("Dragonite", 50, pokemon.BaseDragonite)

	// Apply the Poison status condition to Snorlax
	target.ApplyStatus(pokemon.StatusPoison)

	if (target.Status != pokemon.StatusPoison) {
		t.Fatalf("Expected Poison to be inflicted on Snorlax. Status: %v", target.Status)
	}

	expectedPerTurn := target.MaxHP / 16
	
	if (expectedPerTurn < 1) {
		expectedPerTurn = 1
	}

	for turn := 1; turn <= 6; turn++ {
		hpBefore := target.HP
		move1 := &pokemon.BattleAction{ User: &attacker, Move: pokemon.Splash}
		move2 := &pokemon.BattleAction{ User: &target, Move: pokemon.Splash}

		pokemon.ExecuteTurn(move1, move2)

		poisonDamage := hpBefore - target.HP

		if (poisonDamage < expectedPerTurn - 1 || poisonDamage > expectedPerTurn + 1) {
			t.Errorf("Turn %d: Poison Damage was %d. We expected %d. (Max HP = %d)",
					 turn, poisonDamage, expectedPerTurn, target.MaxHP)
		}
	}

	// Poison should be cleared after 6 turns.
	if (target.Status == pokemon.StatusPoison) {
		t.Errorf("Poison should be cleared after 6 turns. Status Poison still active.")
	}

	// Verifies that a Fainted Pokemon does not take further Poison damage.
	fainted := pokemon.NewPokemon("Snorlax", 50, pokemon.BaseSnorlax)
	
	fainted.ApplyStatus(pokemon.StatusPoison)
	fainted.HP = 0

	move3 := &pokemon.BattleAction{ User: &attacker, Move: pokemon.Splash}
	move4 := &pokemon.BattleAction{ User: &fainted, Move: pokemon.Splash}
	pokemon.ExecuteTurn(move3, move4)

	if (fainted.HP != 0) {
		t.Errorf("Fainted pokemon should not take further Poison damage. HP was changed to %d."
	             , fainted.HP)
	}

	// Verifies that Steel Types are immune to Poison
	steelType := pokemon.NewPokemon("Empoleon", 50, pokemon.BaseEmpoleon)
	steelType.ApplyStatus(pokemon.StatusPoison)
	if steelType.Status == pokemon.StatusPoison {
		t.Errorf("Steel Type Pokemon should be immune to Poison, "+
			"but StatusPoison was applied to Empoleon.")
	}

	// Verifies that Poison Types are immune to Poison
	poisonType := pokemon.NewPokemon("Venusaur", 50, pokemon.BaseVenusaur)
	poisonType.ApplyStatus(pokemon.StatusPoison)
	if poisonType.Status == pokemon.StatusPoison {
		t.Errorf("Poison Type Pokemon should be immune to Poison, "+
			"but StatusPoison was applied to Venusaur.")
	}

	// Verifies that Ghost Types are immune to Poison
	ghostType := pokemon.NewPokemon("Venusaur", 50, pokemon.BaseDecidueye)
	ghostType.ApplyStatus(pokemon.StatusPoison)
	if ghostType.Status == pokemon.StatusPoison {
		t.Errorf("Ghost Type Pokemon should be immune to Poison, "+
			"but StatusPoison was applied to Decidueye.")
	}
}

