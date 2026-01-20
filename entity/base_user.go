package entity

import (
	"slices"

	"github.com/dev-digitalproject/go-simpp-library/enum"
	"github.com/dev-digitalproject/go-simpp-library/pkg/rbac/permission"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/utils/types"
	"github.com/google/uuid"
)

type Role struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Permissions   string `json:"permission_mask"`
	InstituteID   string `json:"institute_id"`
	InstituteName string `json:"institute_name"`
}

func (r *Role) GetPermissions() *permission.BigPerm {
	return permission.NewFromStr(r.Permissions)
}

type User struct {
	modelHasOriginal

	ID       uint   `json:"id"`
	Fullname string `json:"fullname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`

	Position string `json:"position"`

	Permissions string `json:"permission_mask"`

	InstituteID   uuid.UUID  `json:"institute_id"`
	InstituteName string     `json:"institute_name"`
	Institute     *Institute `json:"institute,omitempty"`

	Type  string  `json:"type"`
	Roles []*Role `json:"roles"`

	DiskQuota int64 `json:"disk_quota"`

	Password string `json:"-"`

	AccountStatus       string             `json:"account_status"`
	DigitalSignStatus   string             `json:"digital_sign_status"`
	DigitalSignAccounts []*UserDigitalSign `json:"digital_sign"`

	FavoriteTopics        []*UserFavoriteTopic                                `json:"favorite_topics"`
	FavoriteTopicsMap     map[string]*UserFavoriteTopic                       `json:"favorite_topics_map"`
	FavoriteTopicTypesMap map[enum.UserFavoriteTopicType][]*UserFavoriteTopic `json:"favorite_topic_types_map"`

	bigPerms *permission.BigPerm `json:"-"`
}

func (u *User) GetInstituteName() string {
	if u.InstituteName != "" {
		return u.InstituteName
	}
	if u.Institute != nil {
		return u.Institute.Name
	}
	if len(u.Roles) > 0 {
		return u.Roles[0].InstituteName
	}
	return ""
}

func (u *User) GetPermissions() *permission.BigPerm {
	if u.bigPerms != nil {
		return u.bigPerms
	}

	var perms *permission.BigPerm
	if u.Permissions != "" {
		perms = permission.NewFromStr(u.Permissions)
		u.bigPerms = perms
		return u.bigPerms
	}

	perms = permission.New()
	if len(u.Roles) == 0 {
		return perms
	}

	for _, ur := range u.Roles {
		perms.Union(ur.GetPermissions())
	}

	u.bigPerms = perms
	return u.bigPerms
}

func (u *User) Can(bitIndices ...int) bool {
	return u.GetPermissions().HasAll(bitIndices...)
}

func (u *User) MaybeCan(bitIndices ...int) bool {
	return u.GetPermissions().HasOneOf(bitIndices...)
}

func (u *User) IsUser() bool {
	return u.Can(permission.User)
}

func (u *User) IsProvider() bool {
	return u.Can(permission.Provider)
}

func (u *User) IsChecker() bool {
	return u.Can(permission.Checker)
}

func (u *User) IsApprover() bool {
	return u.Can(permission.Approver)
}

func (u *User) IsMaker() bool {
	return u.Can(permission.Maker)
}

func (u *User) IsSuperAdmin() bool {
	return u.Can(permission.SuperAdmin)
}

func (u *User) IsClaimReviewer() bool {
	return u.Can(permission.ClaimReview)
}

// HACK: workaround for specific role in pusmanpro
func (u *User) IsPusmanpro() bool {
	pusmanproID := "efebf4b8-d24a-4747-8054-f78abf6407bf"
	return u.InstituteID.String() == pusmanproID
}

func (u *User) IsClaimProviderMaker() bool {
	return u.Can(
		permission.Provider,
		permission.Maker,
		permission.Claim,
	)
}

func (u *User) IsClaimUserMaker() bool {
	isUserMaker := u.Can(
		permission.User,
		permission.Maker,
		permission.Claim,
	)
	return isUserMaker && !u.IsClaimReviewer()
}

func (u *User) IsClaimUserApprover() bool {
	return u.Can(
		permission.User,
		permission.Approver,
		permission.Claim,
	)
}

func (u *User) IsDigitalSignVerified() bool {
	return u.DigitalSignStatus == "verified"
}

func (u *User) GetDigitalSignAccount(providerCode string) *UserDigitalSign {
	if providerCode == "" {
		return nil
	}

	for _, acc := range u.DigitalSignAccounts {
		if acc.ProviderCode == providerCode && acc.RegistrationStatus == enum.DigitalSignActive {
			if acc.User == nil {
				acc.User = u
			}
			return acc
		}
	}
	return nil
}

func (u *User) GetDigitalSignAccountEmail(providerCode string) string {
	digitalSignAccount := u.GetDigitalSignAccount(providerCode)
	if digitalSignAccount == nil {
		return u.Email
	}
	return digitalSignAccount.Email
}

func (u *User) HasAccessToInstitute(instituteIDs ...uuid.UUID) bool {
	if len(u.Roles) > 0 {
		for _, role := range u.Roles {
			for _, id := range instituteIDs {
				if role.InstituteID == id.String() {
					return true
				}
			}
		}
	}

	if u.InstituteID != uuid.Nil {
		return slices.Contains(instituteIDs, u.InstituteID)
	}

	return false
}

type UsersIDs struct {
	Ids []uint `json:"ids"`
}

type SimpleUser struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`

	InstituteID   uuid.UUID `json:"institute_id"`
	InstituteName string    `json:"institute_name"`
}

func NewSimpleUsersFromIDs(ids []uint) []*SimpleUser {
	if len(ids) == 0 {
		return nil
	}
	uniqueIDs := types.NewSet[uint]()
	simpleUsers := make([]*SimpleUser, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if uniqueIDs.Contains(id) {
			continue
		}
		uniqueIDs.Add(id)
		simpleUsers = append(simpleUsers, &SimpleUser{
			ID: id,
		})
	}
	return simpleUsers
}

type WaitingUser struct {
	ID       uint   `json:"user_id"`
	Name     string `json:"user_name"`
	Position string `json:"user_position"`
}
