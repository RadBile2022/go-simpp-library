package enum

type UserType string

const (
	UserTypeProvider UserType = "provider"
	UserTypeUser     UserType = "user"
)

func (u UserType) String() string {
	return string(u)
}

type UserRole string

const (
	UserRoleMaker    UserRole = "maker"
	UserRoleChecker  UserRole = "checker"
	UserRoleApprover UserRole = "approver"
)

func (u UserRole) String() string {
	return string(u)
}
