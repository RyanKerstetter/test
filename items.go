package pokemon

type ItemID int

const (
	ItemNone ItemID = iota

	// Healing Berries
	ItemOranBerry // Restores 10 HP when HP drops below Max.
	ItemSitrusBerry // Restores 25% of max HP when HP drops below 50%.

	// Type-Resist Berries
	ItemChilanBerry // Halves damage from a Normal-type move.
	ItemOccaBerry   // Halves damage from a supereffective Fire-type move.
	ItemPasshoBerry // Halves damage from a supereffective Water-type move.
	ItemWacanBerry  // Halves damage from a supereffective Electric-type move.
	ItemRindoBerry  // Halves damage from a supereffective Grass-type move.
	ItemYacheBerry  // Halves damage from a supereffective Ice-type move.
	ItemChopleBerry // Halves damage from a supereffective Fighting-type move.
	ItemKebiaBerry  // Halves damage from a supereffective Poison-type move.
	ItemShucaBerry  // Halves damage from a supereffective Ground-type move.
	ItemCobaBerry   // Halves damage from a supereffective Flying-type move.
	ItemPayapaBerry // Halves damage from a supereffective Psychic-type move.
	ItemTangaBerry  // Halves damage from a supereffective Bug-type move.
	ItemChartiBerry // Halves damage from a supereffective Rock-type move.
	ItemKasibBerry  // Halves damage from a supereffective Ghost-type move.
	ItemHabanBerry  // Halves damage from a supereffective Dragon-type move.
	ItemColburBerry  // Halves damage from a supereffective Dark-type move.
	ItemBabiriBerry  // Halves damage from a supereffective Steel-type move.
	ItemRoseliBerry  // Halves damage from a supereffective Fairy-type move.
	numItems // Sentinel
)

// itemNames maps the itemIDs to their display names.
var itemNames = [numItems]string{
	ItemNone:        	"None",
	ItemOranBerry:   	"Oran Berry",
	ItemSitrusBerry: 	"Sitrus Berry",
	ItemChilanBerry: 	"Chilan Berry",
	ItemOccaBerry:   	"Occa Berry",
	ItemPasshoBerry: 	"Passho Berry",
	ItemWacanBerry:  	"Wacan Berry",
	ItemRindoBerry:  	"Rindo Berry",
	ItemYacheBerry: 	"Yache Berry",
	ItemChopleBerry: 	"Chople Berry",
	ItemKebiaBerry: 	"Kebia Berry",
	ItemShucaBerry: 	"Shuca Berry",
	ItemCobaBerry:  	"Coba Berry",
	ItemPayapaBerry: 	"Payapa Berry",
	ItemTangaBerry: 	"Tanga Berry",
	ItemChartiBerry: 	"Charti Berry",
	ItemKasibBerry: 	"Kasib Berry",
	ItemHabanBerry: 	"Haban Berry",
	ItemColburBerry: 	"Colbur Berry",
	ItemBabiriBerry: 	"Babiri Berry",
	ItemRoseliBerry: 	"Roseli Berry",
}

// itemDescriptions maps the itemIDs to their descriptions.
var itemDescriptions = [numItems]string{
	ItemNone:        	"No item.",
	ItemOranBerry:   	"Restores 10 HP when HP drops below Max.",
	ItemSitrusBerry: 	"Restores 25% of max HP when HP drops below 50%.",
	ItemChilanBerry: 	"Halves damage from a Normal-type move.",
	ItemOccaBerry:   	"Halves damage from a supereffective Fire-type move.",
	ItemPasshoBerry: 	"Halves damage from a supereffective Water-type move.",
	ItemWacanBerry:  	"Halves damage from a supereffective Electric-type move.",
	ItemRindoBerry:  	"Halves damage from a supereffective Grass-type move.",
	ItemYacheBerry: 	"Halves damage from a supereffective Ice-type move.",
	ItemChopleBerry: 	"Halves damage from a supereffective Fighting-type move.",
	ItemKebiaBerry: 	"Halves damage from a supereffective Poison-type move.",
	ItemShucaBerry: 	"Halves damage from a supereffective Ground-type move.",
	ItemCobaBerry:  	"Halves damage from a supereffective Flying-type move.",
	ItemPayapaBerry: 	"Halves damage from a supereffective Psychic-type move.",
	ItemTangaBerry: 	"Halves damage from a supereffective Bug-type move.",
	ItemChartiBerry: 	"Halves damage from a supereffective Rock-type move.",
	ItemKasibBerry: 	"Halves damage from a supereffective Ghost-type move.",
	ItemHabanBerry: 	"Halves damage from a supereffective Dragon-type move.",
	ItemColburBerry: 	"Halves damage from a supereffective Dark-type move.",
	ItemBabiriBerry: 	"Halves damage from a supereffective Steel-type move.",
	ItemRoseliBerry: 	"Halves damage from a supereffective Fairy-type move.",
}

// resistiveTypes maps the type-resist berries to the type they protect against.
var resistiveTypes = [numItems]PokemonType{
	ItemNone:        	TypeNone,
	ItemOranBerry:   	TypeNone,
	ItemSitrusBerry: 	TypeNone,
	ItemChilanBerry: 	TypeNormal,
	ItemOccaBerry:   	TypeFire,
	ItemPasshoBerry: 	TypeWater,
	ItemWacanBerry:  	TypeElectric,
	ItemRindoBerry:  	TypeGrass,
	ItemYacheBerry: 	TypeIce,
	ItemChopleBerry: 	TypeFighting,
	ItemKebiaBerry: 	TypePoison,
	ItemShucaBerry: 	TypeGround,
	ItemCobaBerry:  	TypeFlying,
	ItemPayapaBerry: 	TypePsychic,
	ItemTangaBerry: 	TypeBug,
	ItemChartiBerry: 	TypeRock,
	ItemKasibBerry: 	TypeGhost,
	ItemHabanBerry: 	TypeDragon,
	ItemColburBerry: 	TypeDark,
	ItemBabiriBerry: 	TypeSteel,
	ItemRoseliBerry: 	TypeFairy,
}

// ItemName returns the display name of the item.
func ItemName(id ItemID) string {
	if id < 0 || id >= numItems {
		return "Unknown"
	}
	return itemNames[id]
}

// ItemDescription returns the description of the item.
func ItemDescription(id ItemID) string {
	if id < 0 || id >= numItems {
		return "Unknown item."
	}
	return itemDescriptions[id]
}

// ItemResistType returns the type that the item provides resistance against, or TypeNone if it doesn't provide resistance.
func ItemResistType(id ItemID) PokemonType {
	if id < 0 || id >= numItems {
		return TypeNone
	}
	return resistiveTypes[id]
}

// ItemMultiplier returns the damage multiplier for an item when damaged by a move of the resistive type.
// Returns 0.5 for now, and 1.0 otherwise.
// Prints out if te item was used. 
func ItemMultiplier(item ItemID, moveType PokemonType) (float64, bool) {
    if item < 0 || item >= numItems {
        return 1.0, false
    }
    coveredType := resistiveTypes[item]
    if coveredType != TypeNone && moveType == coveredType {
        return 0.5, true
    }
    return 1.0, false
}