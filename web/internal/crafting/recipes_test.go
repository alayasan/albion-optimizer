package crafting

import (
	"fmt"
	"reflect"
	"testing"
)

func TestRecipeBaseAndEnchanted(t *testing.T) {
	cases := []struct {
		name    string
		base    string
		tier    int
		enchant int
		want    []Ingredient
	}{
		{
			name:    "base",
			base:    "MAIN_SWORD",
			tier:    4,
			enchant: 0,
			want:    []Ingredient{{ItemID: "T4_METALBAR", Count: 16}, {ItemID: "T4_LEATHER", Count: 8}},
		},
		{
			name:    "enchant 4 uses level materials",
			base:    "MAIN_SWORD",
			tier:    4,
			enchant: 4,
			want:    []Ingredient{{ItemID: "T4_METALBAR_LEVEL4", Count: 16}, {ItemID: "T4_LEATHER_LEVEL4", Count: 8}},
		},
		{
			name:    "single ingredient",
			base:    "2H_BOW",
			tier:    4,
			enchant: 0,
			want:    []Ingredient{{ItemID: "T4_PLANKS", Count: 32}},
		},
		{
			name:    "highest tier",
			base:    "MAIN_SWORD",
			tier:    8,
			enchant: 0,
			want:    []Ingredient{{ItemID: "T8_METALBAR", Count: 16}, {ItemID: "T8_LEATHER", Count: 8}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Recipe(tc.base, tc.tier, tc.enchant)
			if !ok {
				t.Fatalf("Recipe(%s, %d, %d) missing", tc.base, tc.tier, tc.enchant)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("ingredients = %+v, want %+v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("ingredient %d = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestRecipeUnknown(t *testing.T) {
	if _, ok := Recipe("NOT_AN_ITEM", 4, 0); ok {
		t.Error("expected no recipe for unknown base")
	}
	if _, ok := Recipe("MAIN_SWORD", 3, 0); ok {
		t.Error("expected no recipe below tier 4")
	}
	if _, ok := Recipe("MAIN_SWORD", 4, 5); ok {
		t.Error("expected no recipe above enchant 4")
	}
}

func TestPlansCoversEveryTierAndEnchant(t *testing.T) {
	plans := Plans("MAIN_SWORD")
	if len(plans) != len(PlanTiers)*len(PlanEnchants) {
		t.Fatalf("plans = %d, want %d", len(plans), len(PlanTiers)*len(PlanEnchants))
	}

	seen := make(map[[2]int]bool)
	for _, plan := range plans {
		seen[[2]int{plan.Tier, plan.Enchant}] = true
		if len(plan.Ingredients) == 0 || len(plan.Ingredients) > 4 {
			t.Errorf("tier %d enchant %d has %d ingredients", plan.Tier, plan.Enchant, len(plan.Ingredients))
		}
	}

	for _, tier := range PlanTiers {
		for _, enchant := range PlanEnchants {
			if !seen[[2]int{tier, enchant}] {
				t.Errorf("missing tier %d enchant %d", tier, enchant)
			}
		}
	}
}

func TestPlansAreOrdered(t *testing.T) {
	previous := Plan{}
	for _, plan := range Plans("MAIN_SWORD") {
		if plan.Tier < previous.Tier {
			t.Fatalf("tier went backwards: %d after %d", plan.Tier, previous.Tier)
		}
		if plan.Tier == previous.Tier && plan.Enchant <= previous.Enchant {
			t.Fatalf("enchant not ascending at tier %d: %d after %d", plan.Tier, plan.Enchant, previous.Enchant)
		}
		previous = plan
	}
}

func TestEveryCraftableItemHasPlans(t *testing.T) {
	// Non-gear entries in the item list have no craftingrequirements.
	skip := map[string]bool{
		"GVGSEASONREWARD_FAMEBUFF":   true,
		"LEARNINGPOINTS_NONTRADABLE": true,
		"QUESTITEM_TOKEN_ROYAL_T4":   true,
	}
	for _, item := range Items() {
		if skip[item.BaseUniqueName] {
			continue
		}
		if len(Plans(item.BaseUniqueName)) == 0 {
			t.Errorf("%s (%s) has no plans", item.UniqueName, item.BaseUniqueName)
		}
	}
}

func TestDragonslayerRecipeShape(t *testing.T) {
	// The Dragonslayer set pins the two conventions the recipe book relies on:
	// refined materials carry the enchant level, the artefact does not, and
	// neither count moves with tier or enchant.
	cases := []struct {
		base       string
		leather    int
		artefactID string
	}{
		{"ARMOR_LEATHER_DRAGON", 16, "ARTEFACT_ARMOR_LEATHER_DRAGON"},
		{"HEAD_LEATHER_DRAGON", 8, "ARTEFACT_HEAD_LEATHER_DRAGON"},
		{"SHOES_LEATHER_DRAGON", 8, "ARTEFACT_SHOES_LEATHER_DRAGON"},
	}
	for _, tc := range cases {
		for tier := 4; tier <= 8; tier++ {
			for enchant := 0; enchant <= 4; enchant++ {
				got, ok := Recipe(tc.base, tier, enchant)
				if !ok {
					t.Fatalf("Recipe(%s, %d, %d) missing", tc.base, tier, enchant)
				}
				material := fmt.Sprintf("T%d_LEATHER", tier)
				if enchant > 0 {
					material += fmt.Sprintf("_LEVEL%d", enchant)
				}
				want := []Ingredient{
					{ItemID: material, Count: tc.leather},
					{ItemID: fmt.Sprintf("T%d_%s", tier, tc.artefactID), Count: 1},
				}
				if len(got) != len(want) {
					t.Fatalf("%s T%d e%d = %+v, want %+v", tc.base, tier, enchant, got, want)
				}
				for i := range want {
					if got[i] != want[i] {
						t.Errorf("%s T%d e%d ingredient %d = %+v, want %+v",
							tc.base, tier, enchant, i, got[i], want[i])
					}
				}
			}
		}
	}
}

func TestRecipeExceptions(t *testing.T) {
	// The template format's exceptions, pinned so a future refactor cannot
	// quietly flatten them: a suffix-placed tier with counts that grow with
	// the output tier, an ingredient tier on a ladder, and a base whose
	// ingredient tier never moves at all.
	cases := []struct {
		name    string
		base    string
		tier    int
		enchant int
		want    []Ingredient
	}{
		{
			name:    "royal sigil keeps its tier at the end",
			base:    "ARMOR_CLOTH_ROYAL",
			tier:    6,
			enchant: 0,
			want: []Ingredient{
				{ItemID: "T6_ARMOR_CLOTH_SET1", Count: 1},
				{ItemID: "QUESTITEM_TOKEN_ROYAL_T6", Count: 16},
			},
		},
		{
			name:    "shapeshifter artefact sits below the output tier",
			base:    "2H_SHAPESHIFTER_SET1",
			tier:    4,
			enchant: 0,
			want: []Ingredient{
				{ItemID: "T4_PLANKS", Count: 20},
				{ItemID: "T4_LEATHER", Count: 12},
				{ItemID: "T3_ALCHEMY_RARE_PANTHER", Count: 2},
			},
		},
		{
			name:    "skillbook stays at tier 4",
			base:    "BAG_INSIGHT",
			tier:    8,
			enchant: 0,
			want: []Ingredient{
				{ItemID: "T8_CLOTH", Count: 8},
				{ItemID: "T8_LEATHER", Count: 8},
				{ItemID: "T4_SKILLBOOK_STANDARD", Count: 1},
			},
		},
	}
	for _, tc := range cases {
		got, ok := Recipe(tc.base, tc.tier, tc.enchant)
		if !ok {
			t.Fatalf("Recipe(%s, %d, %d) missing", tc.base, tc.tier, tc.enchant)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: Recipe(%s, %d, %d) = %+v, want %+v",
				tc.name, tc.base, tc.tier, tc.enchant, got, tc.want)
		}
	}
}

func TestSiegeBannerHasNoEnchantedVariants(t *testing.T) {
	// The dump defines no enchanted SIEGE_BANNER, so the book stores an
	// enchant list instead of the usual five levels.
	if _, ok := Recipe("SIEGE_BANNER", 4, 1); ok {
		t.Error("expected no enchanted SIEGE_BANNER recipe")
	}
	if got := len(Plans("SIEGE_BANNER")); got != len(PlanTiers) {
		t.Errorf("SIEGE_BANNER plans = %d, want %d (enchant 0 at every tier)", got, len(PlanTiers))
	}
}

func TestItemID(t *testing.T) {
	cases := []struct {
		base    string
		tier    int
		enchant int
		want    string
	}{
		{"MAIN_SWORD", 4, 0, "T4_MAIN_SWORD"},
		{"MAIN_SWORD", 8, 3, "T8_MAIN_SWORD@3"},
		{"2H_ARCANESTAFF_CRYSTAL", 6, 1, "T6_2H_ARCANESTAFF_CRYSTAL@1"},
	}
	for _, tc := range cases {
		if got := ItemID(tc.base, tc.tier, tc.enchant); got != tc.want {
			t.Errorf("ItemID(%q, %d, %d) = %q, want %q", tc.base, tc.tier, tc.enchant, got, tc.want)
		}
	}
}
