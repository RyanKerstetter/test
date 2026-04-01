package pokemon

// Holds a persons move choice for the turn.
type BattleAction struct {
	User *Pokemon
	Move Move
}

// Displays what happened after the turn ends.
type TurnResult struct {
	First 			*BattleAction 
	Second 			*BattleAction
	FirstDamage 	int
	SecondDamage 	int
}

// Returns the damage that a move would deal to a defender using the Attacker
// and Defender's stats. 
func CalculateDamage(attacker *Pokemon, move Move, defender *Pokemon) int {
	if (move.Power == 0) {
		return 0
	}

	// Determine what stats to use 
	var atk, def int
	if (move.IsPhysical()) {
		atk = attacker.Attack
		def = defender.Defense
	} else {
		atk = attacker.SpAttack
		def = defender.SpDef
	}

	base := ((2 * attacker.Level / 5 + 2) * move.Power * atk / def) / 50 + 2

	// STAB (Same Type Attack Bonus)
	stab := 1.0
	if (attacker.Type1 == move.Type) {
		stab = 1.5
	}

	// Type Effectiveness
	effectiveness := TypeEffectiveness(move.Type, defender.Type1)

	damage := float64(base) * stab * effectiveness
	return int(damage)
}

func TurnOrder(a, b *BattleAction) (first, second *BattleAction) {
	if (a.Move.Priority >= b.Move.Priority) {
		return a, b
	} else {
		return b, a
	}
}

// Completes a full turn of battle. Determines turn order, applies the
// damage in the correct order, and returns a result of what happened.
func ExecuteTurn(a, b *BattleAction) TurnResult {
	first, second := TurnOrder(a, b)

	result := TurnResult {
		First: first,
		Second: second,
	}

	if (!first.User.IsFainted() && !second.User.IsFainted()) {
		damage := CalculateDamage(first.User, first.Move, second.User)
		second.User.TakeDamage(damage)
		result.FirstDamage = damage
	}

	if (!second.User.IsFainted() && !first.User.IsFainted()) {
		damage := CalculateDamage(second.User, second.Move, first.User)
		first.User.TakeDamage(damage)
		result.SecondDamage = damage
	}

	return result
}