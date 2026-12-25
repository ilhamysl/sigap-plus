package users

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	list, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Users/Index", inertia.Props{
		"users": list,
	})
}

type storeUserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

func (f *storeUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleSuperAdmin, models.RoleAdmin, models.RoleOperator)),
	)
}

func Store(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[storeUserForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Admin biasa hanya boleh membuat akun operator.
	if !actor.IsSuperAdmin() && form.Role != models.RoleOperator {
		return web.Abort(http.StatusForbidden)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	u := models.User{
		Name:     strings.TrimSpace(form.Name),
		Email:    strings.ToLower(strings.TrimSpace(form.Email)),
		Role:     form.Role,
		IsActive: form.IsActive,
		Password: hashed,
	}
	if err := model.Create(r, &u); err != nil {
		return web.Fail(err)
	}
	services.RecordAudit(r, "users", "user.create", fmt.Sprintf("Buat akun %s (%s)", u.Email, u.Role))
	inertia.Flash(r, "toast", "Akun pengguna berhasil dibuat.")
	return web.Back()
}

type updateUserForm struct {
	Name     string `json:"name"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
	Password string `json:"password"`
}

func (f *updateUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleSuperAdmin, models.RoleAdmin, models.RoleOperator)),
	)
}

func Update(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	target, err := model.Query[models.User]().Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[updateUserForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Perlindungan Super Admin & batasan Admin biasa.
	if !actor.IsSuperAdmin() {
		if target.Role != models.RoleOperator || form.Role != models.RoleOperator {
			return web.Abort(http.StatusForbidden)
		}
	}
	if target.ID == actor.ID && (!form.IsActive || form.Role != actor.Role) {
		inertia.Flash(r, "toastError", "Tidak dapat menonaktifkan atau menurunkan role akun Anda sendiri.")
		return web.Back()
	}

	target.Name = strings.TrimSpace(form.Name)
	target.Role = form.Role
	target.IsActive = form.IsActive
	if pw := strings.TrimSpace(form.Password); pw != "" {
		if len(pw) < 8 {
			return web.Invalid("password", "Password baru minimal 8 karakter.")
		}
		hashed, hErr := hash.Make(r, pw)
		if hErr != nil {
			return web.Fail(hErr)
		}
		target.Password = hashed
	}

	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}
	services.RecordAudit(r, "users", "user.update", fmt.Sprintf("Ubah akun %s (role=%s, aktif=%v)", target.Email, target.Role, target.IsActive))
	inertia.Flash(r, "toast", "Akun pengguna berhasil diperbarui.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	target, err := model.Query[models.User]().Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if target.ID == actor.ID {
		inertia.Flash(r, "toastError", "Tidak dapat menghapus akun yang sedang login.")
		return web.Back()
	}
	if !actor.IsSuperAdmin() && target.Role != models.RoleOperator {
		return web.Abort(http.StatusForbidden)
	}
	if target.IsSuperAdmin() {
		inertia.Flash(r, "toastError", "Akun Super Admin terlindungi dan tidak dapat dihapus.")
		return web.Back()
	}
	if err := model.Delete(r, &target); err != nil {
		return web.Fail(err)
	}
	services.RecordAudit(r, "users", "user.delete", fmt.Sprintf("Hapus akun %s (%s)", target.Email, target.Role))
	inertia.Flash(r, "toast", "Akun pengguna berhasil dihapus.")
	return web.Back()
}

func AuditIndex(r *web.Request) *web.Response {
	logs, err := model.Query[models.AuditLog]().OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Users/AuditLogs", inertia.Props{
		"logs": logs,
	})
}
