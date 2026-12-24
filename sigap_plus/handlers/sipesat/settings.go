package sipesat

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func SettingsShow(r *web.Request) *web.Response {
	svc := services.From(r)
	st, err := svc.Sipesat.State(r)
	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}
	groups, _ := svc.Sipesat.WAGroups(r, false)
	if groups == nil {
		groups = []map[string]any{}
	}
	return inertia.Render("Sipesat/Settings", inertia.Props{
		"sipesatState": st,
		"groups":       groups,
		"sipesatError": errMsg,
	})
}

type settingsForm struct {
	Enabled                      bool   `json:"enabled"`
	PollIntervalMin              int    `json:"poll_interval_min"`
	QuietHoursEnabled            bool   `json:"quiet_hours_enabled"`
	QuietStart                   string `json:"quiet_start"`
	QuietEnd                     string `json:"quiet_end"`
	GroupJID                     string `json:"group_jid"`
	PersonalPhone                string `json:"personal_phone"`
	PrivateSendToPersonalEnabled bool   `json:"private_send_to_personal_enabled"`
	PrivateSendToEmployeeEnabled bool   `json:"private_send_to_employee_enabled"`
	AdminPhone                   string `json:"admin_phone"`
	SensitiveKeywords            string `json:"sensitive_keywords"`
	SendPDFAttachment            bool   `json:"send_pdf_attachment"`
	KopPesan                     string `json:"kop_pesan"`
}

func SettingsUpdate(r *web.Request) *web.Response {
	body, err := r.Bind[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if body.PollIntervalMin < 1 {
		body.PollIntervalMin = 5
	}
	payload := map[string]any{
		"enabled":                          body.Enabled,
		"poll_interval_min":                body.PollIntervalMin,
		"quiet_hours_enabled":              body.QuietHoursEnabled,
		"quiet_start":                      strings.TrimSpace(body.QuietStart),
		"quiet_end":                        strings.TrimSpace(body.QuietEnd),
		"group_jid":                        strings.TrimSpace(body.GroupJID),
		"personal_phone":                   strings.TrimSpace(body.PersonalPhone),
		"private_send_to_personal_enabled": body.PrivateSendToPersonalEnabled,
		"private_send_to_employee_enabled": body.PrivateSendToEmployeeEnabled,
		"admin_phone":                      strings.TrimSpace(body.AdminPhone),
		"sensitive_keywords":               strings.TrimSpace(body.SensitiveKeywords),
		"send_pdf_attachment":              body.SendPDFAttachment,
		"kop_pesan":                        strings.TrimSpace(body.KopPesan),
	}
	if err := services.From(r).Sipesat.SaveSettings(r, payload); err != nil {
		inertia.Flash(r, "toastError", err.Error())
		return web.Back()
	}
	services.RecordAudit(r, "sipesat", "settings.update", "Memperbarui pengaturan SIPESAT")
	inertia.Flash(r, "toast", "Pengaturan SIPESAT berhasil disimpan.")
	return web.Back()
}

func WAGroups(r *web.Request) *web.Response {
	refresh := r.URL.Query().Get("refresh") == "1"
	groups, err := services.From(r).Sipesat.WAGroups(r, refresh)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(502)
	}
	return web.JSON(map[string]any{"ok": true, "data": groups})
}
