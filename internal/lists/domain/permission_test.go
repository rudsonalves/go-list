package domain

import "testing"

func TestAllow(t *testing.T) {
	tests := []struct {
		name       string
		role       MembershipRole
		permission Permission
		want       bool
	}{
		{
			"viewer reads items",
			RoleViewer,
			PermissionItemRead,
			true,
		},
		{
			"viewer cannot update items",
			RoleViewer,
			PermissionItemUpdate,
			false,
		},
		{
			"editor creates items",
			RoleEditor,
			PermissionItemCreate,
			true,
		},
		{
			"editor cannot delete list",
			RoleEditor,
			PermissionListDelete,
			false,
		},
		{
			"owner deletes list",
			RoleOwner,
			PermissionListDelete,
			true,
		},
		{
			"unknown role is denied",
			MembershipRole("unknown"),
			PermissionListRead,
			false,
		},
		{
			"unknown permission is denied",
			RoleOwner,
			Permission("unknown"),
			false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Allow(test.role, test.permission)
			if got != test.want {
				t.Errorf(
					"Allow(%q, %q) = %v; want %v",
					test.role,
					test.permission,
					got,
					test.want,
				)
			}
		})
	}
}
