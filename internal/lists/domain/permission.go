package domain

import "slices"

type Permission string

const (
	PermissionListRead   Permission = "list:read"
	PermissionListUpdate Permission = "list:update"
	PermissionListDelete Permission = "list:delete"
	PermissionItemRead   Permission = "item:read"
	PermissionItemCreate Permission = "item:create"
	PermissionItemUpdate Permission = "item:update"
	PermissionItemDelete Permission = "item:delete"
)

var permissionsByRole = map[MembershipRole][]Permission{
	RoleViewer: {
		PermissionListRead,
		PermissionItemRead,
	},
	RoleEditor: {
		PermissionListRead,
		PermissionItemRead,
		PermissionItemCreate,
		PermissionItemUpdate,
		PermissionItemDelete,
	},
	RoleOwner: {
		PermissionListRead,
		PermissionListUpdate,
		PermissionListDelete,
		PermissionItemRead,
		PermissionItemCreate,
		PermissionItemUpdate,
		PermissionItemDelete,
	},
}

func Allow(
	role MembershipRole,
	permission Permission,
) bool {
	return slices.Contains(
		permissionsByRole[role],
		permission,
	)
}
