The Pokemon Battle System has some bugs in the damage and turn logic that need some fixing.  
It is also missing core status condition mechanics.

* **Bug 1: STAB Bonus is not applying to dual type pokemon correctly.**
  * Currently, only one of the types is factoring into the STAB multiplier. 
  * Expected Behavior: The STAB multiplier should be applied to the move if the type matches either of the Attacker's typings.
* **Bug 2: Type Effectiveness is not correctly applied to Defenders.**
  * Currently, the defending pokemon does not correctly calculate type effectiveness for moves. 
  * Expected Behavior: The Defending Pokemon should factor in their typings when calculating how much damage it takes from a given move.
* **Bug 3: Priority Tie picks a random Pokemon to go first.**
  * Currently, if there if both Pokemon use moves of the same Priority, the first move is chosen by random.
  * Expected Behavior: The Calculation should factor in speed to act as a tie breaker in the case of a Priority Tie.  
* **Feature Request 1: End Of Turn Status Damage**
  * The Battle System currently has no logic for damage applied by Status Conditions. Burn and Poison should be implemented.
  * The exact rules for Burn and Poison are documented in the comments at the top of the other move definitions. Read that and implement this as specified there. 
  * They should be fall under type "StatusCondition"
  * They should be applied using "ApplyStatus"
  * They should be named as "StatusX", where X is the name of the Status Condition (First Letter capital)
  * A new category for "Status" moves. Only add: MoveSplash { "Splash", Power: 0, Accuracy: 100, PP: 40, TypeNormal, CategoryStatus } 
* **Feature Request 2: Status Immunities**
  * Some Typings should be immune to certain Status Conditions.
  * Please view the Typings to see where this applies. Implement this for Poison and Burn.
* **Feature Request 3: Stat Stages**
  * The Battle System currently ignores stat stages. Implement a stat stage system with the following behavior:
  * The Pokemon struct must track AttackStage, DefenseStage, SpAttackStage, SpDefStage, and SpeedStage. They range from -6 to +6.
  * The stage multiplier must follow this array, from -6 to +6: [2/8, 2/7, 2/6, 2/5, 2/4, 2/3, 2/2, 3/2, 4/2, 5/2, 6/2, 7/2, 8/2]
  * The offensive stage multiplier and defensive stage multiplier should be applied before computing damage.
  * They should be raised and lowered with RaiseStat and LowerStat. Inputs are StatX and Value were X is the stat being changed.

Do not modify the damage formula itself.

Do not install any additional dependencies or use online connectivity while working on this task.