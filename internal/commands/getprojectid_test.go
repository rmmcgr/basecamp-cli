package commands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetProjectIDWithConfig(t *testing.T) {
	// Create temp dir with .basecamp.yml
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, ".basecamp.yml"), []byte("project_id: 28395586\n"), 0644)

	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)
	os.Chdir(tmpDir)

	tests := []struct {
		name              string
		args              []string
		minPositionalArgs int
		wantProjectID     string
		wantRemaining     []string
	}{
		{
			name:              "no args, minPositional=0",
			args:              []string{},
			minPositionalArgs: 0,
			wantProjectID:     "28395586",
			wantRemaining:     []string{},
		},
		{
			name:              "board_id only, minPositional=1",
			args:              []string{"5437262823"},
			minPositionalArgs: 1,
			wantProjectID:     "28395586",
			wantRemaining:     []string{"5437262823"},
		},
		{
			name:              "board_id with flags, minPositional=1",
			args:              []string{"5437262823", "--column", "Triage"},
			minPositionalArgs: 1,
			wantProjectID:     "28395586",
			wantRemaining:     []string{"5437262823", "--column", "Triage"},
		},
		{
			name:              "two positional args, minPositional=2",
			args:              []string{"111", "222", "--to", "Done"},
			minPositionalArgs: 2,
			wantProjectID:     "28395586",
			wantRemaining:     []string{"111", "222", "--to", "Done"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectID, remaining, err := getProjectID(tt.args, tt.minPositionalArgs)
			if err != nil {
				t.Errorf("getProjectID() unexpected error: %v", err)
				return
			}
			if projectID != tt.wantProjectID {
				t.Errorf("getProjectID() projectID = %v, want %v", projectID, tt.wantProjectID)
			}
			if len(remaining) != len(tt.wantRemaining) {
				t.Errorf("getProjectID() remaining = %v, want %v", remaining, tt.wantRemaining)
			}
		})
	}
}

func TestGetProjectIDWithoutConfig(t *testing.T) {
	// Use a temp dir with NO .basecamp.yml
	tmpDir := t.TempDir()

	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)
	os.Chdir(tmpDir)

	tests := []struct {
		name              string
		args              []string
		minPositionalArgs int
		wantProjectID     string
		wantRemaining     []string
		wantErr           bool
	}{
		{
			name:              "project_id and board_id, minPositional=1",
			args:              []string{"28395586", "5437262823"},
			minPositionalArgs: 1,
			wantProjectID:     "28395586",
			wantRemaining:     []string{"5437262823"},
		},
		{
			name:              "project_id, board_id, and flags, minPositional=1",
			args:              []string{"28395586", "5437262823", "--column", "Triage"},
			minPositionalArgs: 1,
			wantProjectID:     "28395586",
			wantRemaining:     []string{"5437262823", "--column", "Triage"},
		},
		{
			name:              "project_id only, minPositional=0",
			args:              []string{"28395586"},
			minPositionalArgs: 0,
			wantProjectID:     "28395586",
			wantRemaining:     []string{},
		},
		{
			name:              "three positional args, minPositional=2",
			args:              []string{"28395586", "111", "222", "--to", "Done"},
			minPositionalArgs: 2,
			wantProjectID:     "28395586",
			wantRemaining:     []string{"111", "222", "--to", "Done"},
		},
		// Error cases: not enough positional args
		{
			name:              "no args, minPositional=0",
			args:              []string{},
			minPositionalArgs: 0,
			wantErr:           true,
		},
		{
			name:              "no args, minPositional=1",
			args:              []string{},
			minPositionalArgs: 1,
			wantErr:           true,
		},
		{
			name:              "only board_id, no project_id, minPositional=1",
			args:              []string{"5437262823"},
			minPositionalArgs: 1,
			wantErr:           true,
		},
		{
			name:              "board_id with flags but no project_id, minPositional=1",
			args:              []string{"5437262823", "--column", "TRIAGE"},
			minPositionalArgs: 1,
			wantErr:           true,
		},
		{
			name:              "only flags no positional args, minPositional=0",
			args:              []string{"--subject", "Hello", "--content", "World"},
			minPositionalArgs: 0,
			wantErr:           true,
		},
		{
			name:              "one positional with flags, minPositional=2",
			args:              []string{"111", "--to", "Done"},
			minPositionalArgs: 2,
			wantErr:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectID, remaining, err := getProjectID(tt.args, tt.minPositionalArgs)
			if (err != nil) != tt.wantErr {
				t.Errorf("getProjectID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if projectID != tt.wantProjectID {
					t.Errorf("getProjectID() projectID = %v, want %v", projectID, tt.wantProjectID)
				}
				if len(remaining) != len(tt.wantRemaining) {
					t.Errorf("getProjectID() remaining = %v, want %v", remaining, tt.wantRemaining)
				}
			}
		})
	}
}
