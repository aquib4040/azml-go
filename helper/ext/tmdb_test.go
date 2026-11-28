package ext

import (
	"testing"
)

func TestFormatCleanPosterTitle(t *testing.T) {
	tests := []struct {
		input          string
		renameRegex    string
		expectedTitle  string
		expectedSeason string
		expectedYear   string
	}{
		{
			input:          "[[animeshrine.sbs](https://animeshrine.sbs)] S01E01 Black Bullet 480p.mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "[[animeshrine.sbs](https://animeshrine.sbs)] S01E01 Black Bullet 720p.mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "[animeshrine.sbs] S01E01 Black Bullet 480p.mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "[S01E01 ] Black Bullet [480p] [DUAL] [@Anime_Canon](https://t.me/Anime_Canon).mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "[S01E10 ] Black Bullet [480p] [DUAL] [@Anime_Canon](https://t.me/Anime_Canon).mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "Black Bullet S01E01 720p.mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "[Anime_Canon] S01E01 Black Bullet [720p].mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "[SubsPlease] Black Bullet - 01 (1080p) [8B0229F4].mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "",
			expectedYear:   "",
		},
		{
			input:          "Black Bullet (2014) S01E01 1080p WEB-DL.mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "2014",
		},
		{
			input:          "Black.Bullet.2014.1080p.BluRay.x264.mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "",
			expectedYear:   "2014",
		},
		{
			input:          "[Judas] S01E01 Black Bullet.mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "[AnimeShrine] Black Bullet - Season 1 [1080p].mkv",
			expectedTitle:  "Black Bullet",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
		{
			input:          "Lost S01E01 Pilot 720p.mkv",
			expectedTitle:  "Lost",
			expectedSeason: "Season 1",
			expectedYear:   "",
		},
	}

	for _, tt := range tests {
		title, season, year := FormatCleanPosterTitle(tt.input, tt.renameRegex)
		if title != tt.expectedTitle {
			t.Errorf("FormatCleanPosterTitle(%q) title = %q, want %q", tt.input, title, tt.expectedTitle)
		}
		if season != tt.expectedSeason {
			t.Errorf("FormatCleanPosterTitle(%q) season = %q, want %q", tt.input, season, tt.expectedSeason)
		}
		if year != tt.expectedYear {
			t.Errorf("FormatCleanPosterTitle(%q) year = %q, want %q", tt.input, year, tt.expectedYear)
		}
	}
}
