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

func ConnectionsShow(r *web.Request) *web.Response {
	svc := services.From(r)
	st, err := svc.Sipesat.State(r)
	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}
	return inertia.Render("Sipesat/Connections", inertia.Props{
		"sipesatState": st,
		"sipesatError": errMsg,
	})
}

func ConnectionsLiveStatus(r *web.Request) *web.Response {
	svc := services.From(r)
	st, err := svc.Sipesat.State(r)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(502)
	}
	return web.JSON(map[string]any{"ok": true, "data": st})
}

func WAConnect(r *web.Request) *web.Response {
	if _, err := services.From(r).Sipesat.WAConnect(r); err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "wa.connect", "Memulai penautan QR WhatsApp")
	inertia.Flash(r, "toast", "Memulai koneksi QR WhatsApp. Tunggu QR muncul...")
	return web.Back()
}

type pairForm struct {
	Phone string `json:"phone"`
}

func (f *pairForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, rule.Required, rule.Min(8)))
}

func WAPair(r *web.Request) *web.Response {
	form, err := r.Validate[pairForm]()
	if err != nil {
		return web.Fail(err)
	}
	code, err := services.From(r).Sipesat.WAPair(r, strings.TrimSpace(form.Phone))
	if err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "wa.pair", "Meminta kode pairing untuk "+form.Phone)
	inertia.Flash(r, "pairCode", code)
	inertia.Flash(r, "toast", "Kode pairing berhasil dibuat.")
	return web.Back()
}

func WALogout(r *web.Request) *web.Response {
	if err := services.From(r).Sipesat.WALogout(r); err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "wa.logout", "Memutuskan sesi WhatsApp Gateway")
	inertia.Flash(r, "toast", "Sesi WhatsApp berhasil diputuskan.")
	return web.Back()
}

type srikandiConnectForm struct {
	Kode string `json:"kode"`
}

func (f *srikandiConnectForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Kode, rule.Required))
}

func SrikandiConnect(r *web.Request) *web.Response {
	form, err := r.Validate[srikandiConnectForm]()
	if err != nil {
		return web.Fail(err)
	}
	count, err := services.From(r).Sipesat.SrikandiConnect(r, strings.TrimSpace(form.Kode))
	if err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	msg := fmt.Sprintf("SRIKANDI berhasil tersambung (%d naskah terbaca).", count)
	services.RecordAudit(r, "sipesat", "srikandi.connect", msg)
	inertia.Flash(r, "toast", msg)
	return web.Back()
}

func SrikandiCheck(r *web.Request) *web.Response {
	msg, err := services.From(r).Sipesat.SrikandiCheck(r)
	if err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "srikandi.check", msg)
	inertia.Flash(r, "toast", msg)
	return web.Back()
}

func SrikandiDisconnect(r *web.Request) *web.Response {
	if err := services.From(r).Sipesat.SrikandiDisconnect(r); err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "srikandi.disconnect", "Memutuskan koneksi SRIKANDI")
	inertia.Flash(r, "toast", "Koneksi SRIKANDI berhasil diputuskan.")
	return web.Back()
}
