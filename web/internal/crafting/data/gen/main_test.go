package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alayasan/albion-optimizer/web/internal/crafting/recipebook"
)

// sampleFull builds the smallest book Encode accepts: every tier and enchant
// of one base with a single slot per variant.
func sampleFull() recipebook.Full {
	tiers := make(map[int]map[int][]recipebook.Ingredient, recipebook.MaxTier-recipebook.MinTier+1)
	for tier := recipebook.MinTier; tier <= recipebook.MaxTier; tier++ {
		levels := make(map[int][]recipebook.Ingredient, recipebook.MaxEnchant-recipebook.MinEnchant+1)
		for enchant := recipebook.MinEnchant; enchant <= recipebook.MaxEnchant; enchant++ {
			levels[enchant] = []recipebook.Ingredient{
				{ItemID: fmt.Sprintf("T%d_CLOTH", tier), Count: 8},
			}
		}
		tiers[tier] = levels
	}
	return recipebook.Full{"BASE": tiers}
}

// leftover lists every file beside the target, so a test can prove no staged
// temporary survived.
func leftover(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestWriteVerifiedJSONReplacesOnlyAfterRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "recipes.json")
	previous := []byte(`{"OLD": {"slots": []}}`)
	if err := os.WriteFile(path, previous, 0o640); err != nil {
		t.Fatal(err)
	}

	want := sampleFull()
	book, err := recipebook.Encode(want)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// A book whose expansion does not match the dump must fail the check
	// and leave the previous file exactly as it was.
	broken := recipebook.Book{"OTHER": book["BASE"]}
	err = writeVerifiedJSON(path, broken, want)
	if err == nil {
		t.Fatal("writeVerifiedJSON accepted a book that does not round trip")
	}
	if !strings.Contains(err.Error(), "round trip") {
		t.Fatalf("writeVerifiedJSON error %q is not a round-trip failure", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(previous) {
		t.Errorf("failed round trip replaced the previous file with %s", got)
	}
	if names := leftover(t, dir); !reflect.DeepEqual(names, []string{"recipes.json"}) {
		t.Errorf("failed round trip left staged files behind: %v", names)
	}

	// The matching book replaces the file in one step.
	if err := writeVerifiedJSON(path, book, want); err != nil {
		t.Fatalf("writeVerifiedJSON: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var reloaded recipebook.Book
	if err := json.Unmarshal(body, &reloaded); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if !reflect.DeepEqual(reloaded, book) {
		t.Errorf("written book = %+v, want %+v", reloaded, book)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o640); got != want {
		t.Errorf("written file permissions = %04o, want %04o", got, want)
	}
	if names := leftover(t, dir); !reflect.DeepEqual(names, []string{"recipes.json"}) {
		t.Errorf("successful write left staged files behind: %v", names)
	}
}

func TestWriteVerifiedJSONUsesReadablePermissionsForNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipes.json")
	want := sampleFull()
	book, err := recipebook.Encode(want)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	if err := writeVerifiedJSON(path, book, want); err != nil {
		t.Fatalf("writeVerifiedJSON: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o644); got != want {
		t.Errorf("new file permissions = %04o, want %04o", got, want)
	}
}
