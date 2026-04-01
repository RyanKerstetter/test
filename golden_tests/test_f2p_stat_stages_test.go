package golden_tests

import (
	"testing"
	"pokemon"
)

func TestF2P_StatStagesTest(t *testing.T) {
	// Stage 2 Increases Damage Done (Increased Attack)
	attacker1 := pokemon.NewPokemon("Incineroar", 50, pokemon.BaseIncineroar)
	attacker2 := pokemon.NewPokemon("Incineroar", 50, pokemon.BaseIncineroar)
	defender1 := pokemon.NewPokemon("Blastoise",  50, pokemon.BaseBlastoise)
	defender2 := pokemon.NewPokemon("Blastoise",  50, pokemon.BaseBlastoise)

	attacker2.AttackStage = 2

	damageStage0 := pokemon.CalculateDamage(&attacker1, pokemon.MoveCloseCombat, &defender1)
	damageStage2 := pokemon.CalculateDamage(&attacker2, pokemon.MoveCloseCombat, &defender2)

	ratio := float64(damageStage2) / float64(damageStage0)
	if (ratio < 1.8 || ratio > 2.2) {
		t.Errorf("+2 Attack Stage - Ratio was %.2f. We expected a ratio of %.2f. " +
				 "(Stage 0 = %d, Stage 2 = %.2f).", ratio, damageStage0, damageStage2)
	}

	// Stage 2 Increases Damage Taken (Lowered Defense)
	attacker3 := pokemon.NewPokemon("Greninja",  50, pokemon.BaseGreninja)
	defender3 := pokemon.NewPokemon("Empoleon",  50, pokemon.BaseEmpoleon)
	defender4 := pokemon.NewPokemon("Empoleon",  50, pokemon.BaseEmpoleon)

	defender4.SpDefStage = -2
	
	defenseStage0 := pokemon.CalculateDamage(&attacker3, pokemon.MoveSurf, &defender3)
	defenseStageN2 := pokemon.CalculateDamage(&attacker3, pokemon.MoveSurf, &defender4)

	defenseRatio := float64(defenseStageN2) / float64(defenseStage0)
	if (defenseRatio < 1.8 || defenseRatio > 2.2) {
		t.Errorf("-2 SpDef Stage - Ratio was %.2f. We expected a ratio of %.2f. " +
				 "(Stage 0 = %d, Stage 2 = %.2f).", ratio, defenseStage0, defenseStageN2)
	}

	// Cannot go beyond +6 Stages
	upperLimit := pokemon.NewPokemon("Incineroar", 50, pokemon.BaseIncineroar)
	upperLimit.AttackStage = 6
	upperLimit.RaiseStat(pokemon.StatAttack, 1)
	if (upperLimit.AttackStage != 6) {
		t.Errorf("Stat Stages should not exceed +6")
	}

	// Cannot go below -6 Stages
	lowerLimit := pokemon.NewPokemon("Incineroar", 50, pokemon.BaseIncineroar)
	lowerLimit.AttackStage = -6
	lowerLimit.LowerStat(pokemon.StatAttack, 1)
	if (lowerLimit.AttackStage != -6) {
		t.Errorf("Stat Stages should not exceed +6")
	}
}