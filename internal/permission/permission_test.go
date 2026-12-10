package permission

import "testing"

func TestEffective(t *testing.T) {
	cases := []struct {
		name       string
		userID     int64
		ownerID    int64
		global     string
		member     string
		super      bool
		want       string
	}{
		{"super admin 优先", 1, 2, Invisible, Invisible, true, SuperAdmin},
		{"所有者优先于角色配置", 2, 2, Invisible, Invisible, false, Owner},
		{"全局角色较高", 3, 2, Admin, Member, false, Admin},
		{"用户角色较高", 3, 2, Invisible, Admin, false, Admin},
		{"两者都不可见", 3, 2, Invisible, Invisible, false, Invisible},
		{"全局可见", 3, 2, Member, "", false, Member},
		{"无配置", 3, 2, "", "", false, Invisible},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Effective(tc.userID, tc.ownerID, tc.global, tc.member, tc.super); got != tc.want {
				t.Fatalf("Effective() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRoleChecks(t *testing.T) {
	if CanView(Invisible) {
		t.Fatal("invisible 不应可见")
	}
	if !CanView(Member) {
		t.Fatal("member 应可见")
	}
	if CanManageWorkspace(Admin) {
		t.Fatal("admin 不应管理军火库属性")
	}
	if !CanManageWorkspace(Owner) || !CanManageWorkspace(SuperAdmin) {
		t.Fatal("owner/super_admin 应可管理军火库")
	}
	if !CanManageData(Admin) || CanManageData(Member) {
		t.Fatal("数据管理权限判断错误")
	}
}
