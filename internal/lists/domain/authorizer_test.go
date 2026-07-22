package domain

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestAuthorizerAuthorize(t *testing.T) {
	userID := uuid.New()
	listID := uuid.New()
	membership := Membership{ID: uuid.New(), UserID: userID, ListID: listID, Role: RoleEditor}

	tests := []struct {
		name       string
		membership Membership
		repoErr    error
		permission Permission
		wantErr    error
	}{
		{name: "allows sufficient role", membership: membership, permission: PermissionItemCreate},
		{name: "denies insufficient role", membership: Membership{Role: RoleViewer}, permission: PermissionItemCreate, wantErr: ErrPermissionDenied},
		{name: "denies unknown role", membership: Membership{Role: MembershipRole("unknown")}, permission: PermissionListRead, wantErr: ErrPermissionDenied},
		{name: "translates missing membership", repoErr: ErrMembershipNotFound, permission: PermissionListRead, wantErr: ErrPermissionDenied},
		{name: "preserves unexpected repository error", repoErr: errors.New("database unavailable"), permission: PermissionListRead},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &stubMembershipRepository{membership: tt.membership, err: tt.repoErr}
			got, err := NewAuthorizer(repository).Authorize(context.Background(), userID, listID, tt.permission)

			wantErr := tt.wantErr
			if tt.name == "preserves unexpected repository error" {
				wantErr = tt.repoErr
			}
			if wantErr != nil {
				if !errors.Is(err, wantErr) {
					t.Fatalf("Authorize() error = %v, want %v", err, wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Authorize() error = %v", err)
			}
			if got != membership {
				t.Fatalf("Authorize() membership = %#v, want %#v", got, membership)
			}
			if repository.listID != listID || repository.userID != userID {
				t.Fatalf("Find() ids = (%s, %s), want (%s, %s)", repository.listID, repository.userID, listID, userID)
			}
		})
	}
}

type stubMembershipRepository struct {
	membership Membership
	err        error
	listID     uuid.UUID
	userID     uuid.UUID
}

func (s *stubMembershipRepository) Find(_ context.Context, listID, userID uuid.UUID) (Membership, error) {
	s.listID = listID
	s.userID = userID
	return s.membership, s.err
}
