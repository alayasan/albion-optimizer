// Package recipebook holds the on-disk template format of recipes.json and
// expands a template into concrete tier and enchant recipes.
//
// The dump defines every tier 4-8 by every enchant 0-4 of every base, but
// almost all of those variants are the same recipe with the tier swapped in.
// Storing them all cost 1.4 MB; a template stores one reference recipe per
// base and derives the rest:
//
//	item       the family id with the tier and the _LEVEL decoration stripped
//	count      the count at tier 4; tierCounts overrides the other tiers
//	level      appends _LEVEL<enchant> to item when the enchant is above zero
//	tierMap    the ingredient tier when it is not the output tier
//	suffixTier puts the tier after the family (QUESTITEM_TOKEN_ROYAL_T4)
//	           instead of before it (T4_METALBAR)
//
// Encode compresses a full book and fails loudly on any variant the rules
// cannot express, so a game data change stops the generator instead of
// quietly dropping a recipe.
package recipebook

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
)

// Tier and enchant bounds of the book.
const (
	MinTier    = 4
	MaxTier    = 8
	MinEnchant = 0
	MaxEnchant = 4
)

// Ingredient is one material and how many are needed.
type Ingredient struct {
	ItemID string `json:"item"`
	Count  int    `json:"count"`
}

// Slot is one ingredient position of a recipe, stored once per base.
type Slot struct {
	Item       string      `json:"item"`
	Count      int         `json:"count"`
	Level      bool        `json:"level,omitempty"`
	TierCounts map[int]int `json:"tierCounts,omitempty"`
	TierMap    map[int]int `json:"tierMap,omitempty"`
	SuffixTier bool        `json:"suffixTier,omitempty"`
}

// Base is the template of one craftable base item.
type Base struct {
	Slots []Slot `json:"slots"`
	// Enchants lists the enchant levels the dump defines when that is not
	// every level from MinEnchant to MaxEnchant: SIEGE_BANNER has no
	// enchanted variants at all. Absent means all of them.
	Enchants []int `json:"enchants,omitempty"`
}

// Book is the whole template file: base unique name -> template.
type Book map[string]Base

// Full is every concrete variant the dump defines: base -> tier -> enchant ->
// ingredients. Encode turns one into a Book; Expand turns it back.
type Full map[string]map[int]map[int][]Ingredient

// Expand returns the ingredients of one tier and enchant level of a base item.
// ok is false when the base or the variant is not in the book.
func Expand(book Book, base string, tier, enchant int) ([]Ingredient, bool) {
	template, ok := book[base]
	if !ok || tier < MinTier || tier > MaxTier || enchant < MinEnchant || enchant > MaxEnchant {
		return nil, false
	}
	if !template.hasEnchant(enchant) {
		return nil, false
	}
	ingredients := make([]Ingredient, len(template.Slots))
	for i, slot := range template.Slots {
		ingredients[i] = slot.expand(tier, enchant)
	}
	return ingredients, true
}

// hasEnchant reports whether the base has a recipe at this enchant level.
func (b Base) hasEnchant(enchant int) bool {
	if len(b.Enchants) == 0 {
		return enchant >= MinEnchant && enchant <= MaxEnchant
	}
	for _, level := range b.Enchants {
		if level == enchant {
			return true
		}
	}
	return false
}

// expand derives one variant from the template slot.
func (s Slot) expand(tier, enchant int) Ingredient {
	item := s.Item
	if s.Level && enchant > MinEnchant {
		item += "_LEVEL" + strconv.Itoa(enchant)
	}
	ingredientTier := tier
	if mapped, ok := s.TierMap[tier]; ok {
		ingredientTier = mapped
	}
	if s.SuffixTier {
		item += "_T" + strconv.Itoa(ingredientTier)
	} else {
		item = "T" + strconv.Itoa(ingredientTier) + "_" + item
	}
	count := s.Count
	if override, ok := s.TierCounts[tier]; ok {
		count = override
	}
	return Ingredient{ItemID: item, Count: count}
}

// Encode compresses a full book into the template form. Every base must
// carry every tier in range, because Expand derives them all from the
// template, and every variant is checked against the derivation rules;
// anything that does not fit returns an error naming the base, slot and
// variant that broke.
func Encode(full Full) (Book, error) {
	bases := make([]string, 0, len(full))
	for base := range full {
		bases = append(bases, base)
	}
	sort.Strings(bases)

	book := make(Book, len(full))
	for _, base := range bases {
		template, err := encodeBase(base, full[base])
		if err != nil {
			return nil, err
		}
		book[base] = template
	}
	return book, nil
}

func encodeBase(base string, tiers map[int]map[int][]Ingredient) (Base, error) {
	// The template expands to every tier in range, so a base that is
	// missing one would make Expand invent a variant the dump never had.
	for tier := MinTier; tier <= MaxTier; tier++ {
		if _, ok := tiers[tier]; !ok {
			return Base{}, fmt.Errorf("%s: no T%d variant", base, tier)
		}
	}

	reference, ok := tiers[MinTier][MinEnchant]
	if !ok {
		return Base{}, fmt.Errorf("%s: no T%d enchant %d variant", base, MinTier, MinEnchant)
	}

	// Every tier carries the same enchant levels, or the per-base list below
	// could not describe the book, and all of them stay inside the bounds
	// Expand derives.
	enchants := make([]int, 0, len(tiers[MinTier]))
	for enchant := range tiers[MinTier] {
		if enchant < MinEnchant || enchant > MaxEnchant {
			return Base{}, fmt.Errorf("%s: enchant %d is outside the supported range %d-%d",
				base, enchant, MinEnchant, MaxEnchant)
		}
		enchants = append(enchants, enchant)
	}
	sort.Ints(enchants)
	for tier, levels := range tiers {
		if tier < MinTier || tier > MaxTier {
			return Base{}, fmt.Errorf("%s: tier T%d is outside the supported range T%d-T%d",
				base, tier, MinTier, MaxTier)
		}
		if len(levels) != len(enchants) {
			return Base{}, fmt.Errorf("%s: T%d has %d enchant levels, T%d has %d",
				base, tier, len(levels), MinTier, len(enchants))
		}
		for enchant := range levels {
			if !contains(enchants, enchant) {
				return Base{}, fmt.Errorf("%s: T%d enchant %d has no T%d counterpart",
					base, tier, enchant, MinTier)
			}
		}
	}

	template := Base{Slots: make([]Slot, len(reference))}
	for i, line := range reference {
		slot, err := encodeSlot(base, i, line, len(reference), tiers)
		if err != nil {
			return Base{}, err
		}
		template.Slots[i] = slot
	}
	if !allEnchants(enchants) {
		template.Enchants = enchants
	}
	return template, nil
}

// variant is one slot of one variant, taken apart.
type variant struct {
	level *int
	count int
	tier  int
}

func encodeSlot(base string, index int, reference Ingredient, refSlots int, tiers map[int]map[int][]Ingredient) (Slot, error) {
	family, _, refLevel, style, err := splitID(reference.ItemID)
	if err != nil {
		return Slot{}, fmt.Errorf("%s slot %d: %w", base, index, err)
	}
	if refLevel != nil {
		return Slot{}, fmt.Errorf("%s slot %d: reference variant %s carries an enchant decoration",
			base, index, reference.ItemID)
	}

	// Take the slot apart in every variant, checking the family and the tier
	// placement never move, and noting whether anything is level decorated.
	seen := make(map[int]map[int]variant, len(tiers))
	decorated := false
	for tier, levels := range tiers {
		for enchant, lines := range levels {
			if len(lines) != refSlots {
				return Slot{}, fmt.Errorf("%s T%d enchant %d has %d slots, the reference has %d",
					base, tier, enchant, len(lines), refSlots)
			}
			got, gotTier, gotLevel, gotStyle, err := splitID(lines[index].ItemID)
			if err != nil {
				return Slot{}, fmt.Errorf("%s slot %d T%d enchant %d: %w",
					base, index, tier, enchant, err)
			}
			if got != family {
				return Slot{}, fmt.Errorf("%s slot %d: family %q at T%d enchant %d, %q at the reference",
					base, index, got, tier, enchant, family)
			}
			if gotStyle != style {
				return Slot{}, fmt.Errorf("%s slot %d: tier placement changes at T%d enchant %d",
					base, index, tier, enchant)
			}
			if gotLevel != nil {
				decorated = true
			}
			if seen[tier] == nil {
				seen[tier] = make(map[int]variant, len(levels))
			}
			seen[tier][enchant] = variant{level: gotLevel, count: lines[index].Count, tier: gotTier}
		}
	}

	// Now that decorated is known, the rest of the rules: _LEVEL<enchant>
	// exactly when decorated and the enchant is above zero, counts never move
	// with the enchant, and the ingredient tier never follows the enchant.
	counts := make(map[int]int, len(seen))
	tierMap := map[int]int{}
	for tier, levels := range seen {
		atZero := levels[MinEnchant]
		counts[tier] = atZero.count
		if atZero.tier != tier {
			tierMap[tier] = atZero.tier
		}
		for enchant, got := range levels {
			wantLevel := decorated && enchant > MinEnchant
			if wantLevel != (got.level != nil) || (got.level != nil && *got.level != enchant) {
				return Slot{}, fmt.Errorf("%s slot %d T%d enchant %d: _LEVEL decoration %v, want %v (slot decorated=%v)",
					base, index, tier, enchant, got.level, wantLevel, decorated)
			}
			if got.count != atZero.count {
				return Slot{}, fmt.Errorf("%s slot %d: count %d at T%d enchant %d, %d at enchant 0",
					base, index, got.count, tier, enchant, atZero.count)
			}
			if got.tier != atZero.tier {
				return Slot{}, fmt.Errorf("%s slot %d: tier T%d at T%d enchant %d, T%d at enchant 0",
					base, index, got.tier, tier, enchant, atZero.tier)
			}
		}
	}

	slot := Slot{
		Item:       family,
		Count:      counts[MinTier],
		Level:      decorated,
		SuffixTier: style == styleSuffix,
	}
	for tier, count := range counts {
		if tier != MinTier && count != slot.Count {
			if slot.TierCounts == nil {
				slot.TierCounts = map[int]int{}
			}
			slot.TierCounts[tier] = count
		}
	}
	if len(tierMap) > 0 {
		slot.TierMap = tierMap
	}
	return slot, nil
}

// idStyle is where the tier sits in an item id.
type idStyle int

const (
	stylePrefix idStyle = iota
	styleSuffix
)

var (
	tierPrefix  = regexp.MustCompile(`^T(\d+)_`)
	tierSuffix  = regexp.MustCompile(`_T(\d+)$`)
	levelSuffix = regexp.MustCompile(`_LEVEL(\d+)$`)
)

// splitID takes an item id apart into its family, ingredient tier, enchant
// decoration and tier placement.
func splitID(id string) (family string, tier int, level *int, style idStyle, err error) {
	rest, matched := id, false
	if m := tierPrefix.FindStringSubmatch(id); m != nil {
		tier, err = strconv.Atoi(m[1])
		rest, style, matched = id[len(m[0]):], stylePrefix, true
	} else if m := tierSuffix.FindStringSubmatch(id); m != nil {
		tier, err = strconv.Atoi(m[1])
		rest, style, matched = id[:len(id)-len(m[0])], styleSuffix, true
	}
	if err != nil {
		return "", 0, nil, 0, fmt.Errorf("bad tier in %q", id)
	}
	if !matched {
		return "", 0, nil, 0, fmt.Errorf("ingredient %q carries no tier", id)
	}
	if m := levelSuffix.FindStringSubmatch(rest); m != nil {
		value, convErr := strconv.Atoi(m[1])
		if convErr != nil {
			return "", 0, nil, 0, fmt.Errorf("bad level in %q", id)
		}
		level = &value
		rest = rest[:len(rest)-len(m[0])]
	}
	if rest == "" {
		return "", 0, nil, 0, fmt.Errorf("ingredient %q has an empty family", id)
	}
	return rest, tier, level, style, nil
}

func contains(values []int, want int) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func allEnchants(enchants []int) bool {
	if len(enchants) != MaxEnchant-MinEnchant+1 {
		return false
	}
	for i, enchant := range enchants {
		if enchant != MinEnchant+i {
			return false
		}
	}
	return true
}
