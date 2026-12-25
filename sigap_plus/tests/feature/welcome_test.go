package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestRedirectsToLogin(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.WithoutRedirects().Get("/dashboard").AssertRedirect("/login")
}

func TestLoginInactiveUserBlockedAndLogout(t *testing.T) {
	client := tests.New(t)
	activeUser := client.Create(factories.User, func(u *models.User) {
		u.Email = "operator@jagoanlupa.xyz"
		u.Role = models.RoleOperator
		u.IsActive = true
	})
	client.Create(factories.User, func(u *models.User) {
		u.Email = "inactive@jagoanlupa.xyz"
		u.Role = models.RoleOperator
		u.IsActive = false
	})

	// Akun nonaktif tidak boleh login
	client.From("/login").Post("/login", url.Values{
		"email":    {"inactive@jagoanlupa.xyz"},
		"password": {"password"},
	}).AssertGuest()

	// Akun aktif berhasil login -> redirect ke /dashboard
	client.Post("/login", url.Values{
		"email":    {activeUser.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&activeUser)

	client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.role", models.RoleOperator)

	// Logout
	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestRBACOperatorBoundaries(t *testing.T) {
	client := tests.New(t)
	operator := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleOperator
		u.IsActive = true
	})

	asOp := client.ActingAs(&operator)

	// Halaman operasional yang diizinkan untuk operator
	asOp.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	asOp.Get("/sipesat/letters").AssertOK().AssertInertia("Sipesat/Letters")
	asOp.Get("/sipesat/employees").AssertOK().AssertInertia("Sipesat/Employees")
	asOp.Get("/sipesat/connections").AssertOK().AssertInertia("Sipesat/Connections")

	// Rute kritis yang wajib diblokir (403 Forbidden) bagi operator
	asOp.Get("/sipesat/settings").AssertForbidden()
	asOp.Post("/sipesat/settings", url.Values{}).AssertForbidden()
	asOp.Post("/sipesat/wa/logout", nil).AssertForbidden()
	asOp.Post("/sipesat/srikandi/disconnect", nil).AssertForbidden()
	asOp.Get("/users").AssertForbidden()
	asOp.Post("/users", url.Values{}).AssertForbidden()
	asOp.Get("/audit-logs").AssertForbidden()
}

func TestRBACAdminAndSuperAdminBoundaries(t *testing.T) {
	client := tests.New(t)
	superAdmin := client.Create(factories.User, func(u *models.User) {
		u.Email = "super@jagoanlupa.xyz"
		u.Role = models.RoleSuperAdmin
		u.IsActive = true
	})
	admin := client.Create(factories.User, func(u *models.User) {
		u.Email = "admin@jagoanlupa.xyz"
		u.Role = models.RoleAdmin
		u.IsActive = true
	})

	// Admin dapat mengakses Pengaturan & Manajemen User, tetapi bukan Audit Log
	asAdmin := client.ActingAs(&admin)
	asAdmin.Get("/sipesat/settings").AssertOK().AssertInertia("Sipesat/Settings")
	asAdmin.Get("/users").AssertOK().AssertInertia("Users/Index")
	asAdmin.Get("/audit-logs").AssertForbidden()

	// Admin boleh membuat akun operator
	asAdmin.From("/users").Post("/users", url.Values{
		"name":      {"Operator Baru"},
		"email":     {"op.baru@jagoanlupa.xyz"},
		"role":      {models.RoleOperator},
		"password":  {"Rahasia123!"},
		"is_active": {"true"},
	}).AssertRedirect("/users")

	client.AssertDatabaseHas("sigap_users", db.Values{
		"email": "op.baru@jagoanlupa.xyz",
		"role":  models.RoleOperator,
	})
	client.AssertDatabaseHas("sigap_audit_logs", db.Values{
		"module": "users",
		"action": "user.create",
	})

	// Admin dilarang membuat akun admin/super_admin atau menghapus super_admin
	asAdmin.From("/users").Post("/users", url.Values{
		"name":     {"Admin Ilegal"},
		"email":    {"ilegal@jagoanlupa.xyz"},
		"role":     {models.RoleAdmin},
		"password": {"Rahasia123!"},
	}).AssertForbidden()
	asAdmin.From("/users").Delete(fmt.Sprintf("/users/%d", superAdmin.ID)).AssertForbidden()

	// Super Admin dapat mengakses Audit Log dan membuat akun admin
	asSuper := client.NewBrowser().ActingAs(&superAdmin)
	asSuper.Get("/audit-logs").AssertOK().AssertInertia("Users/AuditLogs")
	asSuper.From("/users").Post("/users", url.Values{
		"name":      {"Admin Bidang"},
		"email":     {"admin.bidang@jagoanlupa.xyz"},
		"role":      {models.RoleAdmin},
		"password":  {"Rahasia123!"},
		"is_active": {"true"},
	}).AssertRedirect("/users")

	client.AssertDatabaseHas("sigap_users", db.Values{
		"email": "admin.bidang@jagoanlupa.xyz",
		"role":  models.RoleAdmin,
	})
}

func TestSipesatInternalProxySendsInternalSecret(t *testing.T) {
	const testSecret = "super-rahasia-internal-sigap-12345"
	var gotSecret string
	var createdName string

	mockEngine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSecret = r.Header.Get("X-Internal-Secret")
		if gotSecret != testSecret {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "unauthorized"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/employees":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"data": []map[string]any{
					{"id": 10, "name": "Budi Santoso", "aliases": "19800101", "wa_number": "6281234567890", "is_active": true},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/employees":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			createdName, _ = body["name"].(string)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": body})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]any{}})
		}
	}))
	defer mockEngine.Close()

	client := tests.New(t, laraveltest.Env(map[string]string{
		"SIPESAT_API_URL":     mockEngine.URL,
		"INTERNAL_API_SECRET": testSecret,
	}))
	operator := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleOperator
		u.IsActive = true
	})

	asOp := client.ActingAs(&operator)
	asOp.Get("/sipesat/employees").
		AssertOK().
		AssertInertia("Sipesat/Employees").
		AssertPropCount("employees", 1).
		AssertProp("employees.0.name", "Budi Santoso")

	asOp.From("/sipesat/employees").Post("/sipesat/employees", url.Values{
		"name":      {"Siti Rahma"},
		"aliases":   {"Siti, 19900202"},
		"wa_number": {"081299998888"},
		"is_active": {"true"},
	}).AssertRedirect("/sipesat/employees")

	if gotSecret != testSecret {
		t.Fatalf("X-Internal-Secret = %q, want %q", gotSecret, testSecret)
	}
	if createdName != "Siti Rahma" {
		t.Fatalf("created employee name = %q, want %q", createdName, "Siti Rahma")
	}
	client.AssertDatabaseHas("sigap_audit_logs", db.Values{
		"module": "sipesat",
		"action": "employee.create",
	})
}
