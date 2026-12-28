package recipebook

import (
	"fmt"
	"reflect"
	"testing"
)

// variants builds every tier and enchant variant of one base from a recipe
// function, the shape buildRecipes produces from the dump.
func variants(recipe func(tier, enchant int) []Ingredient) map[int]map[int][]Ingredient {
	tiers := make(map[int]map[int][]Ingredient, MaxTier-MinTier+1)
	for tier := MinTier; tier <= MaxTier; tier++ {
		levels := make(map[int][]Ingredient, MaxEnchant-MinEnchant+1)
		for enchant := MinEnchant; enchant <= MaxEnchant; enchant++ {
			levels[enchant] = recipe(tier, enchant)
		}
		tiers[tier] = levels
	}
	return tiers
}

// onlyBaseVariant builds a base whose tiers all carry enchant 0 alone, the
// way SIEGE_BANNER comes out of the dump.
func onlyBaseVariant(recipe func(tier int) []Ingredient) map[int]map[int][]Ingredient {
	tiers := make(map[int]map[int][]Ingredient, MaxTier-MinTier+1)
	for tier := MinTier; tier <= MaxTier; tier++ {
		tiers[tier] = map[int][]Ingredient{MinEnchant: recipe(tier)}
	}
	return tiers
}

// sampleBook exercises every exception the template format has to express:
// the _LEVEL decoration, counts that move with tier, an ingredient tier that
// follows a ladder, a suffix-placed tier and a base without enchanted
// variants.
func sampleBook() Full {
	return Full{
		"DRAGON": variants(func(tier, enchant int) []Ingredient {
			material := fmt.Sprintf("T%d_LEATHER", tier)
			if enchant > 0 {
				material += fmt.Sprintf("_LEVEL%d", enchant)
			}
			return []Ingredient{
				{ItemID: material, Count: 16},
				{ItemID: fmt.Sprintf("T%d_ARTEFACT_ARMOR_LEATHER_DRAGON", tier), Count: 1},
			}
		}),
		"ROYAL": variants(func(tier, enchant int) []Ingredient {
			return []Ingredient{
				{ItemID: fmt.Sprintf("T%d_ARMOR_CLOTH_SET1", tier), Count: 1},
				{ItemID: fmt.Sprintf("QUESTITEM_TOKEN_ROYAL_T%d", tier), Count: 4 << (tier - MinTier)},
			}
		}),
		"SHAPESHIFTER": variants(func(tier, enchant int) []Ingredient {
			ladder := map[int]int{4: 3, 5: 5, 6: 5, 7: 7, 8: 7}[tier]
			return []Ingredient{{ItemID: fmt.Sprintf("T%d_ALCHEMY_RARE_PANTHER", ladder), Count: tier % 2}}
		}),
		"BANNER": onlyBaseVariant(func(tier int) []Ingredient {
			return []Ingredient{{ItemID: fmt.Sprintf("T%d_PLANKS", tier), Count: 4}}
		}),
	}
}

func TestEncodeExpandRoundTrip(t *testing.T) {
	full := sampleBook()
	book, err := Encode(full)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	for base, tiers := range full {
		for tier, levels := range tiers {
			for enchant, want := range levels {
				got, ok := Expand(book, base, tier, enchant)
				if !ok {
					t.Errorf("%s T%d enchant %d does not expand", base, tier, enchant)
					continue
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s T%d enchant %d = %+v, want %+v", base, tier, enchant, got, want)
				}
			}
		}
	}

	// Nothing expands beyond what the dump described: the banner has no
	// enchanted variants and no tier outside the bounds appears.
	for base := range book {
		for tier := MinTier; tier <= MaxTier; tier++ {
			for enchant := MinEnchant; enchant <= MaxEnchant; enchant++ {
				if _, ok := Expand(book, base, tier, enchant); !ok {
					continue
				}
				if _, exists := full[base][tier][enchant]; !exists {
					t.Errorf("%s T%d enchant %d expands but is not in the dump", base, tier, enchant)
				}
			}
		}
	}

	if _, ok := Expand(book, "BANNER", MinTier, 1); ok {
		t.Error("BANNER expanded an enchanted variant")
	}
	if _, ok := Expand(book, "NOT_A_BASE", MinTier, MinEnchant); ok {
		t.Error("expanded an unknown base")
	}
}

func TestEncodeRejectsWhatCannotBeDerived(t *testing.T) {
	cases := []struct {
		name string
		book Full
	}{
		{
			// A count that moves with the enchant has nowhere to live: the
			// template stores one count per tier.
			name: "count moves with enchant",
			book: Full{"DRIFT": {
				4: {
					0: []Ingredient{{ItemID: "T4_CLOTH", Count: 8}},
					1: []Ingredient{{ItemID: "T4_CLOTH_LEVEL1", Count: 9}},
				},
			}},
		},
		{
			// The family is the anchor of every derivation; a variant that
			// swaps it has no template.
			name: "family moves between variants",
			book: Full{"DRIFT": {
				4: {
					0: []Ingredient{{ItemID: "T4_CLOTH", Count: 8}},
					1: []Ingredient{{ItemID: "T4_LEATHER_LEVEL1", Count: 8}},
				},
			}},
		},
		{
			// The book derives tiers 4-8 only; anything else would expand
			// into a variant the dump never had.
			name: "tier outside the range",
			book: Full{"DRIFT": {
				9: {0: []Ingredient{{ItemID: "T9_CLOTH", Count: 8}}},
			}},
		},
	}

	for _, tc := range cases {
		if _, err := Encode(tc.book); err == nil {
			t.Errorf("%s: Encode accepted a book it cannot derive", tc.name)
		}
	}
}
