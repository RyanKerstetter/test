package golden_tests

import (
	"testing"
	"pokemon"
)

func TestF2P_DualTypeDefenderEffectiveness(t *testing.T) {
	// Checks 4x Damage and 2x Damage. Gyarados should be 4x as Electric has a 2x multipler on both Water and Flying.
	blastoise := pokemon.NewPokemon("Blastoise", 50, pokemon.BaseBlastoise)
	gyarados := pokemon.NewPokemon("Gyarados", 50, pokemon.BaseGyarados)
	electivire := pokemon.NewPokemon("Electivire", 50, pokemon.BaseElectivire)

	damageBlastoise := pokemon.CalculateDamage(&electivire, pokemon.MoveThunderbolt, &blastoise)
	damageGyarados := pokemon.CalculateDamage(&electivire, pokemon.MoveThunderbolt, &gyarados)

	if (damageGyarados <= damageBlastoise) {
		t.Errorf("4x Vs. 2x Effectiveness: Gyarados (%d Damage Taken) should take more damage " + 
				 "than Blastoise (%d Damage Taken)", damageGyarados, damageBlastoise)
	}

	// Ratio should be around 2.0. Will differ due to defense stats, but the parameters have that into account. 
	ratio := float64(damageGyarados) / float64(damageBlastoise)
	if (ratio < 1.6 || ratio > 2.5) {
		t.Errorf("4x/2x damage ratio. We got %.2f when we want around 2.0 " + 
				 "- Gyarados = %d, Blastoise = %d)", ratio, damageGyarados, damageBlastoise)
	}

	// Checks 0.25x Damage and 0.5x Damage. Empoleon should take 0.25x damage 
	feraligatr := pokemon.NewPokemon("Feraligatr", 50, pokemon.BaseFeraligatr)
	empoleon := pokemon.NewPokemon("Empoleon", 50, pokemon.BaseEmpoleon)
	mamoswine := pokemon.NewPokemon("Mamoswine", 50, pokemon.BaseMamoswine)

	damageFeraligatr := pokemon.CalculateDamage(&mamoswine, pokemon.MoveIceBeam, &empoleon)
	damageEmpoleon := pokemon.CalculateDamage(&mamoswine, pokemon.MoveIceBeam, &feraligatr)

	// Water and Steel both resist Ice for 0.5x Damage. Together they make 0.25x.
	if (damageEmpoleon >= damageFeraligatr) {
		t.Errorf("0.25x Vs. 0.5x Effectiveness: Empoleon (%d Damage Taken) should take less damage " +
				 " than Feraligatr (%d Damage Taken).", damageEmpoleon, damageFeraligatr)
	}


}