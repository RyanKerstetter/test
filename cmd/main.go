package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"pokemon"
)

func main() {
	fmt.Println("|- - - - - - -- - - - - - -|");
	fmt.Println("|  Pokemon Storage System  |");
	fmt.Println("| Type 'help' for commands |");
	fmt.Println("|- - - - - - -- - - - - - -|");
	fmt.Println("");

	// Demo 
	roster := map[string]pokemon.BaseStats{
		"Charizard":    pokemon.BaseCharizard,
		"Blastoise":    pokemon.BaseBlastoise,
		"Venusaur":     pokemon.BaseVenusaur,
		"Gengar":       pokemon.BaseGengar,
		"Gyarados":     pokemon.BaseGyarados,
		"Snorlax":      pokemon.BaseSnorlax,
		"Greninja":     pokemon.BaseGreninja,
		"Lucario":      pokemon.BaseLucario,
		"Togekiss":     pokemon.BaseTogekiss,
		"Incineroar":   pokemon.BaseIncineroar,
		"Dragonite":    pokemon.BaseDragonite,
		"Hawlucha":     pokemon.BaseHawlucha,
	}
 
	moveList := map[string]pokemon.Move{
		"Flamethrower": pokemon.MoveFlamethrower,
		"Surf":         pokemon.MoveSurf,
		"SolarBeam":    pokemon.MoveSolarBeam,
		"Thunderbolt":  pokemon.MoveThunderbolt,
		"BraveBird":    pokemon.MoveBraveBird,
		"Earthquake":   pokemon.MoveEarthquake,
		"ShadowBall":   pokemon.MoveShadowBall,
		"CloseCombat":  pokemon.MoveCloseCombat,
		"AquaJet":      pokemon.MoveAquaJet,
		"QuickAttack":  pokemon.MoveQuickAttack,
		"ExtremeSpeed": pokemon.MoveExtremeSpeed,
		"IceBeam":      pokemon.MoveIceBeam,
	}

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Available Pokemon: ", rosterNames(roster))
	fmt.Println("Available Moves: ", moveNames(moveList))
	fmt.Println()

	p1 := select
}

func selectPokemon(s *bufio.Scanner, player string, moves map[string]pokemon.Move) pokemon.Move {
	for {
		fmr.Printf("%s - choose a Move", player)
		s.Scan()
		name := strings.TrimSpace(s.Text())

		if m, ok := moves[name]; ok {
			return m
		}

		fmt.Printf("Unknown move - %s. Please try again.\n", name)

	}
}

func rosterNames(r map[string]pokemon.BaseStats) string {
	names := make([]string, 0, len(r))

	for k := range r {
		names = append(names, k)
	}
	
	return strings.Join(names, ", ")
}

func moveNames(m map[String]pokemon.Move) string {
	names := make([]string, 0, len(m))

	for k := range m {
		names = append(names, k)
	}

	return strings.Join(names, ", ")
}