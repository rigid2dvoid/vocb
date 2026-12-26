package notebook

import (
	"errors"
	"testing"
)

func TestParseEntry(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantEnglish string
		wantMeaning string
		wantErr     error
	}{
		{
			name:        "basic pair",
			line:        "run = berlari",
			wantEnglish: "run",
			wantMeaning: "berlari",
		},
		{
			name:        "outer whitespace is syntax",
			line:        "  run  =  berlari  ",
			wantEnglish: "run",
			wantMeaning: "berlari",
		},
		{
			name:        "case and interior spacing are preserved",
			line:        "Break  the Ice = Mencairkan suasana",
			wantEnglish: "Break  the Ice",
			wantMeaning: "Mencairkan suasana",
		},
		{
			name:        "only the first equals splits the line",
			line:        "a = b = c",
			wantEnglish: "a",
			wantMeaning: "b = c",
		},
		{
			name:    "missing separator",
			line:    "run berlari",
			wantErr: ErrMissingEquals,
		},
		{
			name:    "empty english",
			line:    " = berlari",
			wantErr: ErrEmptyEnglish,
		},
		{
			name:    "empty meaning",
			line:    "run =   ",
			wantErr: ErrEmptyMeaning,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			english, meaning, err := ParseEntry(tt.line)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ParseEntry(%q) error = %v, want %v", tt.line, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseEntry(%q) unexpected error: %v", tt.line, err)
			}
			if english != tt.wantEnglish || meaning != tt.wantMeaning {
				t.Fatalf("ParseEntry(%q) = (%q, %q), want (%q, %q)",
					tt.line, english, meaning, tt.wantEnglish, tt.wantMeaning)
			}
		})
	}
}

func TestFilterIdiomsSearchesEnglishOnlyIgnoringCase(t *testing.T) {
	entries := []IdiomEntry{
		{ID: 3, English: "Once in a BLUE moon", Meaning: "jarang sekali"},
		{ID: 2, English: "break the ice", Meaning: "blue skies"},
		{ID: 1, English: "hit the books", Meaning: "belajar giat"},
	}

	got := FilterIdioms(entries, "  blue ")
	if len(got) != 1 || got[0].ID != 3 {
		t.Fatalf("FilterIdioms(blue) = %#v, want only entry 3", got)
	}

	if got := FilterIdioms(entries, "jarang"); len(got) != 0 {
		t.Fatalf("FilterIdioms must not search meanings, got %#v", got)
	}

	if got := FilterIdioms(entries, "BOOKS"); len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("FilterIdioms(BOOKS) = %#v, want only entry 1", got)
	}

	if got := FilterIdioms(entries, "   "); len(got) != len(entries) || got[0].ID != 3 {
		t.Fatalf("blank query should preserve all entries in order, got %#v", got)
	}
}
