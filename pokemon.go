package main

type Pokemon struct {
	ID                     int                  `json:"id"`
	Name                   string               `json:"name"`
	BaseExperience         int                  `json:"base_experience"`
	Height                 int                  `json:"height"`
	IsDefault              bool                 `json:"is_default"`
	Order                  int                  `json:"order"`
	Weight                 int                  `json:"weight"`
	Abilities              []PokemonAbility     `json:"abilities"`
	Forms                  []NamedAPIResource   `json:"forms"`
	GameIndices            []VersionGameIndex   `json:"game_indices"`
	HeldItems              []PokemonHeldItem    `json:"held_items"`
	LocationAreaEncounters string               `json:"location_area_encounters"`
	Moves                  []PokemonMove        `json:"moves"`
	Species                NamedAPIResource     `json:"species"`
	Sprites                PokemonSprites       `json:"sprites"`
	Cries                  PokemonCries         `json:"cries"`
	Stats                  []PokemonStat        `json:"stats"`
	Types                  []PokemonType        `json:"types"`
	PastTypes              []PokemonPastType    `json:"past_types"`
	PastAbilities          []PokemonPastAbility `json:"past_abilities"`
}

type PokemonAbility struct {
	IsHidden bool             `json:"is_hidden"`
	Slot     int              `json:"slot"`
	Ability  NamedAPIResource `json:"ability"`
}

type VersionGameIndex struct {
	GameIndex int              `json:"game_index"`
	Version   NamedAPIResource `json:"version"`
}

type PokemonHeldItem struct {
	Item           NamedAPIResource         `json:"item"`
	VersionDetails []PokemonHeldItemVersion `json:"version_details"`
}

type PokemonHeldItemVersion struct {
	Rarity  int              `json:"rarity"`
	Version NamedAPIResource `json:"version"`
}

type PokemonMove struct {
	Move                NamedAPIResource         `json:"move"`
	VersionGroupDetails []PokemonMoveVersionInfo `json:"version_group_details"`
}

type PokemonMoveVersionInfo struct {
	LevelLearnedAt  int              `json:"level_learned_at"`
	VersionGroup    NamedAPIResource `json:"version_group"`
	MoveLearnMethod NamedAPIResource `json:"move_learn_method"`
	Order           int              `json:"order"`
}

type PokemonSprites struct {
	BackDefault      *string        `json:"back_default"`
	BackFemale       *string        `json:"back_female"`
	BackShiny        *string        `json:"back_shiny"`
	BackShinyFemale  *string        `json:"back_shiny_female"`
	FrontDefault     *string        `json:"front_default"`
	FrontFemale      *string        `json:"front_female"`
	FrontShiny       *string        `json:"front_shiny"`
	FrontShinyFemale *string        `json:"front_shiny_female"`
	Other            SpriteOther    `json:"other"`
	Versions         map[string]any `json:"versions"` // simplify, too many nested gens
}

type SpriteOther struct {
	DreamWorld      SpriteResource `json:"dream_world"`
	Home            SpriteResource `json:"home"`
	OfficialArtwork SpriteResource `json:"official-artwork"`
	Showdown        SpriteResource `json:"showdown"`
}

type SpriteResource struct {
	FrontDefault     *string `json:"front_default"`
	FrontFemale      *string `json:"front_female"`
	FrontShiny       *string `json:"front_shiny"`
	FrontShinyFemale *string `json:"front_shiny_female"`
	BackDefault      *string `json:"back_default"`
	BackFemale       *string `json:"back_female"`
	BackShiny        *string `json:"back_shiny"`
	BackShinyFemale  *string `json:"back_shiny_female"`
}

type PokemonCries struct {
	Latest string `json:"latest"`
	Legacy string `json:"legacy"`
}

type PokemonStat struct {
	BaseStat int              `json:"base_stat"`
	Effort   int              `json:"effort"`
	Stat     NamedAPIResource `json:"stat"`
}

type PokemonType struct {
	Slot int              `json:"slot"`
	Type NamedAPIResource `json:"type"`
}

type PokemonPastType struct {
	Generation NamedAPIResource `json:"generation"`
	Types      []PokemonType    `json:"types"`
}

type PokemonPastAbility struct {
	Generation NamedAPIResource   `json:"generation"`
	Abilities  []PastAbilityEntry `json:"abilities"`
}

type PastAbilityEntry struct {
	Ability  *NamedAPIResource `json:"ability"` // nullable
	IsHidden bool              `json:"is_hidden"`
	Slot     int               `json:"slot"`
}
