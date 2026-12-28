package crafting

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/alayasan/albion-optimizer/web/internal/crafting/recipebook"
)

//go:embed data/recipes.json
var recipesJSON []byte

// Ingredient is one material and how many are needed.
type Ingredient = recipebook.Ingredient

// recipes.json is a template book generated from the ao-bin-dumps exports by
// data/gen: one reference recipe per base, with the tier, enchant and count
// variations derived at lookup time instead of stored. Point the generator at
// both dumps and regenerate after a game patch:
//
//	AODP_FULL=~/ao-bin-dumps/items.json \
//	AODP_FORMATTED=~/ao-bin-dumps/formatted/items.json \
//	go generate ./internal/crafting
//
//go:generate go run ./data/gen

// recipes maps base unique name -> recipe template.
var recipes recipebook.Book

func init() {
	if err := json.Unmarshal(recipesJSON, &recipes); err != nil {
		panic(fmt.Sprintf("crafting: parse embedded recipes: %v", err))
	}
}

// ItemID builds the market item id of one tier and enchant variant of a base item.
// The base variant has no enchant suffix, enchanted ones use "@1" through "@4".
func ItemID(baseUniqueName string, tier, enchant int) string {
	id := fmt.Sprintf("T%d_%s", tier, baseUniqueName)
	if enchant > 0 {
		id += "@" + strconv.Itoa(enchant)
	}
	return id
}

// Recipe returns the ingredients for one tier and enchant level of a base item.
// The variant is derived from the template on every call.
func Recipe(baseUniqueName string, tier, enchant int) ([]Ingredient, bool) {
	return recipebook.Expand(recipes, baseUniqueName, tier, enchant)
}

// Tiers and enchants shown in the crafting plan table.
var (
	PlanTiers    = []int{4, 5, 6, 7, 8}
	PlanEnchants = []int{0, 1, 2, 3, 4}
)

// Plan is one row of the crafting table: a tier and enchant variant and the
// materials its recipe needs.
type Plan struct {
	Tier        int
	Enchant     int
	Ingredients []Ingredient
}

// Plans returns every craftable tier and enchant variant of a base item, ordered by
// tier and then enchant. Variants without a recipe are skipped.
func Plans(baseUniqueName string) []Plan {
	plans := make([]Plan, 0, len(PlanTiers)*len(PlanEnchants))
	for _, tier := range PlanTiers {
		for _, enchant := range PlanEnchants {
			ingredients, ok := Recipe(baseUniqueName, tier, enchant)
			if !ok {
				continue
			}
			plans = append(plans, Plan{
				Tier:        tier,
				Enchant:     enchant,
				Ingredients: ingredients,
			})
		}
	}
	return plans
}
