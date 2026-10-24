package user

func IsValidPermission(permission string) bool {
	switch Permissions(permission) {
	case None, View, Edit, Owner:
		return true
	}
	return false
}
