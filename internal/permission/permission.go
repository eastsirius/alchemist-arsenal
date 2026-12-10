package permission

// 角色编码（由高到低）。
const (
	SuperAdmin = "super_admin"
	Owner      = "owner"
	Admin      = "admin"
	Member     = "member"
	Invisible  = "invisible"
)

var ranks = map[string]int{
	SuperAdmin: 100,
	Owner:      80,
	Admin:      60,
	Member:     40,
	Invisible:  0,
}

// Rank 返回角色等级，未知角色按不可见处理。
func Rank(role string) int {
	if r, ok := ranks[role]; ok {
		return r
	}
	return ranks[Invisible]
}

// Higher 返回两个角色中较高者。
func Higher(a, b string) string {
	if Rank(a) >= Rank(b) {
		return a
	}
	return b
}

// IsAssignable 判断是否是可以配置给全局角色或用户角色的角色。
func IsAssignable(role string) bool {
	return role == Admin || role == Member || role == Invisible
}

// Effective 计算用户在军火库中的有效角色。
func Effective(userID, ownerID int64, globalRole, memberRole string, superAdmin bool) string {
	if superAdmin {
		return SuperAdmin
	}
	if userID == ownerID {
		return Owner
	}
	if memberRole == "" {
		memberRole = Invisible
	}
	if globalRole == "" {
		globalRole = Invisible
	}
	return Higher(globalRole, memberRole)
}

// CanView 判断角色是否能看到军火库。
func CanView(role string) bool {
	return Rank(role) >= Rank(Member)
}

// CanManageWorkspace 判断角色是否可以管理军火库属性、成员与转让（所有者及以上）。
func CanManageWorkspace(role string) bool {
	return Rank(role) >= Rank(Owner)
}

// CanManageData 判断角色是否可以管理军火库数据（管理员及以上）。
func CanManageData(role string) bool {
	return Rank(role) >= Rank(Admin)
}
