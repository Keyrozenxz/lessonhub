package workspace

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeStore struct{}

func (f fakeStore) Create(ctx context.Context, name string) (Workspace, error) {
	return Workspace{ID: 1, Name: name}, nil
}

func (f fakeStore) GetByID(ctx context.Context, id int64) (Workspace, error) {
	return Workspace{}, ErrNotFound
}

func TestCreate_EmptyName(t *testing.T) {
	service := NewService(nil)

	_, err := service.Create(t.Context(), "   ")

	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("got error %v, want %v", err, ErrInvalidName)
	}
}

func TestCreate_NameTooLong(t *testing.T) {
	service := NewService(nil)

	name := strings.Repeat("я", 101)
	_, err := service.Create(t.Context(), name)

	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("got error %v, want %v", err, ErrInvalidName)
	}
}

func TestCreate_TrimsName(t *testing.T) {
	service := NewService(fakeStore{})

	ws, err := service.Create(t.Context(), "   Гитара    ")
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	if ws.Name != "Гитара" {
		t.Errorf("got name %q, want %q", ws.Name, "Гитара")
	}
}

func TestCreate_ValidatesName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "empty", input: "", wantErr: ErrInvalidName},
		{name: "only spaces", input: "   ", wantErr: ErrInvalidName},
		{name: "101 characters", input: strings.Repeat("я", 101), wantErr: ErrInvalidName},
		{name: "100 characters", input: strings.Repeat("я", 100), wantErr: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(fakeStore{})

			_, err := service.Create(t.Context(), tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}
