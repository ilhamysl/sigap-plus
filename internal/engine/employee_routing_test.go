package engine

import (
	"reflect"
	"testing"

	"go-srikandi/internal/storage"
)

func TestNormalizeWANumber(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"0812-3456-7890", "6281234567890", true},
		{"+62 812 3456 7890", "6281234567890", true},
		{"81234567890", "6281234567890", true},
		{"006281234567890", "6281234567890", true},
		{"6281234567890", "6281234567890", true},
		{"12345", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeWANumber(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("NormalizeWANumber(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMatchEmployeesWordBoundaryAndAliases(t *testing.T) {
	emps := []storage.Employee{
		{ID: 1, Name: "Adi", Aliases: "198008232011011006", WANumber: "6281111111111", IsActive: true},
		{ID: 2, Name: "Aswar", Aliases: "Aswar ST, M.Si", WANumber: "6282222222222", IsActive: true},
		{ID: 3, Name: "Budi Santoso", Aliases: "Budi S.", WANumber: "6283333333333", IsActive: false}, // nonaktif
	}

	// "Adi" tidak boleh cocok dengan "Adit" atau "Hadi" (word-boundary)
	if m := MatchEmployees("Permohonan Cuti an. Adit dan Hadi", emps); len(m) != 0 {
		t.Fatalf("expected no match for partial word, got %+v", m)
	}

	// Cocok case-insensitive pada nama
	m1 := MatchEmployees("Permohonan Cuti Tahunan an. ASWAR, ST., M.Si.", emps)
	if len(m1) != 1 || m1[0].ID != 2 {
		t.Fatalf("expected Aswar match, got %+v", m1)
	}

	// Cocok lewat alias/NIP
	m2 := MatchEmployees("Surat Keterangan NIP 198008232011011006", emps)
	if len(m2) != 1 || m2[0].ID != 1 {
		t.Fatalf("expected Adi match via NIP alias, got %+v", m2)
	}

	// Karyawan nonaktif tidak boleh dicocokkan
	if m3 := MatchEmployees("Surat Pensiun Budi Santoso", emps); len(m3) != 0 {
		t.Fatalf("expected inactive employee to be ignored, got %+v", m3)
	}
}

func TestResolvePrivateTargetsAllFourCombinations(t *testing.T) {
	emps := []storage.Employee{
		{ID: 1, Name: "Aswar", Aliases: "19800823", WANumber: "6281200000001", IsActive: true},
		{ID: 2, Name: "Rina", Aliases: "Rina Dewi", WANumber: "6281200000002", IsActive: true},
	}

	// 1. Hanya Personal aktif
	cfg1 := &storage.AppSetting{
		PersonalPhone:                "0812-0000-0099",
		PrivateSendToPersonalEnabled: true,
		PrivateSendToEmployeeEnabled: false,
	}
	r1 := ResolvePrivateTargets(cfg1, "Permohonan Cuti an. Aswar", "", emps)
	if !reflect.DeepEqual(r1.Targets, []string{"6281200000099"}) {
		t.Fatalf("case 1 (personal only): got %v", r1.Targets)
	}

	// 2. Hanya Karyawan aktif (cocok di perihal & fallback ke PDF)
	cfg2 := &storage.AppSetting{
		PersonalPhone:                "0812-0000-0099",
		PrivateSendToPersonalEnabled: false,
		PrivateSendToEmployeeEnabled: true,
	}
	r2a := ResolvePrivateTargets(cfg2, "Permohonan Cuti an. Aswar", "", emps)
	if !reflect.DeepEqual(r2a.Targets, []string{"6281200000001"}) || r2a.MatchedIn != "perihal" {
		t.Fatalf("case 2a (employee via perihal): got %+v", r2a)
	}
	r2b := ResolvePrivateTargets(cfg2, "Permohonan Cuti Tahunan", "Yang bertanda tangan: Rina Dewi", emps)
	if !reflect.DeepEqual(r2b.Targets, []string{"6281200000002"}) || r2b.MatchedIn != "pdf" {
		t.Fatalf("case 2b (employee via pdf): got %+v", r2b)
	}
	r2c := ResolvePrivateTargets(cfg2, "Permohonan Cuti Tahunan", "Tidak ada nama cocok", emps)
	if len(r2c.Targets) != 0 || r2c.SkipReason == "" {
		t.Fatalf("case 2c (employee no match): expected empty targets + skip reason, got %+v", r2c)
	}

	// 3. Keduanya aktif + deduplikasi bila nomor personal == nomor karyawan
	cfg3a := &storage.AppSetting{
		PersonalPhone:                "0812-0000-0001", // sama dengan WA Aswar
		PrivateSendToPersonalEnabled: true,
		PrivateSendToEmployeeEnabled: true,
	}
	r3a := ResolvePrivateTargets(cfg3a, "Permohonan Cuti an. Aswar", "", emps)
	if !reflect.DeepEqual(r3a.Targets, []string{"6281200000001"}) {
		t.Fatalf("case 3a (both active, dedup same number): got %v", r3a.Targets)
	}

	cfg3b := &storage.AppSetting{
		PersonalPhone:                "0812-0000-0099",
		PrivateSendToPersonalEnabled: true,
		PrivateSendToEmployeeEnabled: true,
	}
	r3b := ResolvePrivateTargets(cfg3b, "Permohonan Cuti an. Aswar dan Rina", "", emps)
	if !reflect.DeepEqual(r3b.Targets, []string{"6281200000099", "6281200000001", "6281200000002"}) {
		t.Fatalf("case 3b (both active, distinct numbers): got %v", r3b.Targets)
	}

	// 4. Keduanya nonaktif
	cfg4 := &storage.AppSetting{
		PersonalPhone:                "0812-0000-0099",
		PrivateSendToPersonalEnabled: false,
		PrivateSendToEmployeeEnabled: false,
	}
	r4 := ResolvePrivateTargets(cfg4, "Permohonan Cuti an. Aswar", "", emps)
	if len(r4.Targets) != 0 || r4.SkipReason == "" {
		t.Fatalf("case 4 (both disabled): expected empty targets + skip reason, got %+v", r4)
	}
}
