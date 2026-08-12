package model

import "testing"

// Ролийн хамрах хүрээ буруу байвал эрхийн цоорхой үүснэ (§5).
func TestRoleScope(t *testing.T) {
	cases := []struct {
		role         Role
		valid        bool
		super        bool
		seesAllSites bool
		seesOnlySelf bool
	}{
		{RoleSuper, true, true, true, false},
		{RoleHR, true, false, true, false},
		{RoleAccountant, true, false, true, false},
		{RoleSiteManager, true, false, false, false},
		{RoleForeman, true, false, false, false},
		{RoleMechanic, true, false, false, false},
		{RoleSupply, true, false, false, false},
		{RoleEmployee, true, false, false, true},
		{Role("hacker"), false, false, false, false},
		{Role(""), false, false, false, false},
	}

	for _, tc := range cases {
		t.Run(string(tc.role), func(t *testing.T) {
			if got := tc.role.Valid(); got != tc.valid {
				t.Errorf("Valid() = %v, хүлээсэн %v", got, tc.valid)
			}
			if got := tc.role.IsSuper(); got != tc.super {
				t.Errorf("IsSuper() = %v, хүлээсэн %v", got, tc.super)
			}
			if got := tc.role.SeesAllSites(); got != tc.seesAllSites {
				t.Errorf("SeesAllSites() = %v, хүлээсэн %v", got, tc.seesAllSites)
			}
			if got := tc.role.SeesOnlySelf(); got != tc.seesOnlySelf {
				t.Errorf("SeesOnlySelf() = %v, хүлээсэн %v", got, tc.seesOnlySelf)
			}
		})
	}
}

// Объектын дарга ба бригадир нь ЗӨВХӨН харьяалагдах объектоо харна (§5).
// Энэ нь эрхийн хамгийн чухал хил — өөрчлөгдвөл тест унана.
func TestSiteManagerAndForemanAreScoped(t *testing.T) {
	for _, role := range []Role{RoleSiteManager, RoleForeman, RoleMechanic, RoleSupply, RoleEmployee} {
		if role.SeesAllSites() {
			t.Fatalf("%s роль бүх объектыг харах ёсгүй", role)
		}
	}
}

func TestAllRolesHaveNames(t *testing.T) {
	for _, role := range AllRoles {
		if !role.Valid() {
			t.Errorf("%s роль Valid() = false", role)
		}
		if role.Name() == string(role) {
			t.Errorf("%s ролийн монгол нэр байхгүй", role)
		}
	}
}

func TestEnumValidation(t *testing.T) {
	if !SiteStatusActive.Valid() || SiteStatus("deleted").Valid() {
		t.Error("SiteStatus.Valid() буруу")
	}
	if !GeofenceCorridor.Valid() || GeofenceType("square").Valid() {
		t.Error("GeofenceType.Valid() буруу")
	}
	if !ContractSeasonal.Valid() || ContractType("intern").Valid() {
		t.Error("ContractType.Valid() буруу")
	}
	if !PayPieceRate.Valid() || PayType("bonus").Valid() {
		t.Error("PayType.Valid() буруу")
	}
}

func TestRoleStrings(t *testing.T) {
	got := RoleStrings(RoleHR, RoleForeman)
	if len(got) != 2 || got[0] != "hr" || got[1] != "foreman" {
		t.Fatalf("RoleStrings = %v", got)
	}
}
