package sipesat

import (
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

type employeeForm struct {
	Name     string `json:"name"`
	Aliases  string `json:"aliases"`
	WANumber string `json:"wa_number"`
	IsActive bool   `json:"is_active"`
}

func (f *employeeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.WANumber, rule.Required, rule.Min(8), rule.Max(32)),
	)
}

func EmployeesIndex(r *web.Request) *web.Response {
	list, err := services.From(r).Sipesat.ListEmployees(r)
	var errMsg string
	if err != nil {
		errMsg = err.Error()
		list = []services.SipesatEmployee{}
	}
	if list == nil {
		list = []services.SipesatEmployee{}
	}
	return inertia.Render("Sipesat/Employees", inertia.Props{
		"employees":    list,
		"sipesatError": errMsg,
	})
}

func EmployeesStore(r *web.Request) *web.Response {
	form, err := r.Validate[employeeForm]()
	if err != nil {
		return web.Fail(err)
	}
	payload := map[string]any{
		"name":      strings.TrimSpace(form.Name),
		"aliases":   strings.TrimSpace(form.Aliases),
		"wa_number": strings.TrimSpace(form.WANumber),
		"is_active": form.IsActive,
	}
	if err := services.From(r).Sipesat.CreateEmployee(r, payload); err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "employee.create", "Tambah pegawai: "+form.Name)
	inertia.Flash(r, "toast", "Pegawai berhasil ditambahkan.")
	return web.Back()
}

func EmployeesUpdate(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[employeeForm]()
	if err != nil {
		return web.Fail(err)
	}
	payload := map[string]any{
		"name":      strings.TrimSpace(form.Name),
		"aliases":   strings.TrimSpace(form.Aliases),
		"wa_number": strings.TrimSpace(form.WANumber),
		"is_active": form.IsActive,
	}
	if err := services.From(r).Sipesat.UpdateEmployee(r, int64(id), payload); err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "employee.update", fmt.Sprintf("Ubah pegawai #%d: %s", id, form.Name))
	inertia.Flash(r, "toast", "Data pegawai berhasil diperbarui.")
	return web.Back()
}

func EmployeesDestroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Sipesat.DeleteEmployee(r, int64(id)); err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "employee.delete", fmt.Sprintf("Hapus pegawai #%d", id))
	inertia.Flash(r, "toast", "Data pegawai berhasil dihapus.")
	return web.Back()
}
