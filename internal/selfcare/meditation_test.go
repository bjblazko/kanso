// SPDX-License-Identifier: Apache-2.0

package selfcare

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMeditationsComplete(t *testing.T) {
	if len(Voices()) < 2 || len(Meditations()) < 2 {
		t.Fatalf("voices %d, meditations %d", len(Voices()), len(Meditations()))
	}
	for _, m := range Meditations() {
		for i, l := range m.Lines {
			if l.De == "" || l.En == "" || l.Pause <= 0 {
				t.Errorf("%s line %d without both languages or a pause", m.ID, i+1)
			}
		}
		if m.Title.En == "" || m.Lead.De == "" {
			t.Errorf("%s: title or lead missing", m.ID)
		}
	}
}

// Every line exists as a small clip in every language and voice (made with
// tools/meditation, see its README).
func TestMeditationClipsPresentAndSmall(t *testing.T) {
	const most = 120 << 10
	for _, m := range Meditations() {
		for _, lang := range []string{"de", "en"} {
			for _, v := range Voices() {
				for i := range m.Lines {
					fi, err := os.Stat(filepath.Join("..", "..", "web", "static", filepath.FromSlash(m.AudioPath(v.ID, lang, i))))
					if err != nil {
						t.Errorf("missing: %v", err)
						continue
					}
					if fi.Size() > most {
						t.Errorf("%s/%s/%s: %d KiB", v.ID, lang, fi.Name(), fi.Size()>>10)
					}
				}
			}
		}
	}
}

func TestMeditationGroups(t *testing.T) {
	seen := map[string]bool{}
	last := -1
	for _, m := range Meditations() {
		i := slices.Index(Groups, m.Group)
		if i < 0 || i < last {
			t.Fatalf("%s: group %q unknown or out of order", m.ID, m.Group)
		}
		last = i
		seen[m.Group] = true
	}
	if len(seen) != len(Groups) {
		t.Errorf("groups used: %v", seen)
	}
}
