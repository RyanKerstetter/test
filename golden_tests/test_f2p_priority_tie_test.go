package golden_tests

import (
	"testing"
	"pokemon"
)

func TestF2P_PriorityTieResolution(t *testing.T) {
	// Testing Priority 0 Tie.
	// Greninja (Speed 122) and Snorlax (Speed 30) both use a move with no priority.
	// Greninja should get its turn first due to the greater Speed stat.
	snorlax := pokemon.NewPokemon("Snorlax", 50, pokemon.BaseSnorlax)
	greninja := pokemon.NewPokemon("Greninja", 50, pokemon.BaseGreninja)

	snorlaxTurnA := &pokemon.BattleAction{ User: &snorlax, Move: pokemon.MoveBodySlam }
	greninjaTurnA := &pokemon.BattleAction{ User: &greninja, Move: pokemon.MoveSurf }

	first, _ := pokemon.TurnOrder(snorlaxTurnA, greninjaTurnA)
	if (first.User.Name != "Greninja") {
		t.Errorf("Priority 0 Tie - Greninja (Speed %d) should go before " +
				 "Snorlax (Speed %d).", greninja.Speed, snorlax.Speed)
	}

	// Testing Priority 1 Tie.
	// Greninja (Speed 122) and Hawlucha (Speed 118) both use a move with Priority 1
	// Greninja should get its turn first due to the slightly greater Speed stat.
	hawlucha := pokemon.NewPokemon("Hawlucha", 50, pokemon.BaseHawlucha)

	greninjaTurnB := &pokemon.BattleAction{ User: &greninja, Move: pokemon.MoveAquaJet }
	hawluchaTurn := &pokemon.BattleAction{ User: &greninja, Move: pokemon.MoveMachPunch }

	firstP1, _ := pokemon.TurnOrder(hawluchaTurn, greninjaTurnB)
	if (firstP1.User.Name != "Greninja") {
		t.Errorf("Priority 1 Tie - Greninja (Speed %d) should go before " +
				 "Hawlucha (Speed %d).", greninja.Speed, hawlucha.Speed)
	}

	// Testing Higher Priority VS. Higher Speed
	// Snorlax (Speed 30) uses Extreme Speed (Priority 2)
	// Greninja (Speed 122) uses Surf (Priority 0)
	// Snorlax should get its turn first due to the greater priority. 

	snorlaxTurnB := &pokemon.BattleAction{ User: &snorlax, Move: pokemon.MoveExtremeSpeed }
	// greninjaTurn := &pokemon.BattleAction{ User: &greninja, Move: pokemon.MoveSurf }

	firstP2, _ := pokemon.TurnOrder(greninjaTurnA, snorlaxTurnB)
	if (firstP2.User.Name != "Snorlax") {
		t.Errorf("Priority 2 VS. Priority 0. Snorlax (Extreme Speed) should " + 
				 "go before Greninja (Surf).")
	}

}