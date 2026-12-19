package database_test

import (
	"errors"
	"testing"

	"github.com/gomvn/gomvn/internal/database"
)

func TestValidateDriverCGO(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		driver  string
		cgo     bool
		wantErr bool
	}{
		{name: "sqlite without cgo", driver: "sqlite", cgo: false, wantErr: true},
		{name: "empty driver without cgo", driver: "", cgo: false, wantErr: true},
		{name: "unknown driver without cgo", driver: "mongodb", cgo: false, wantErr: true},
		{name: "sqlite with cgo", driver: "sqlite", cgo: true, wantErr: false},
		{name: "mysql without cgo", driver: "mysql", cgo: false, wantErr: false},
		{name: "postgres without cgo", driver: "postgres", cgo: false, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := database.ValidateDriverCGO(tt.driver, tt.cgo)
			if tt.wantErr {
				if !errors.Is(err, database.ErrCGORequired) {
					t.Fatalf("expected ErrCGORequired, got %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
