package storage

import "time"

const (
	StatusMati         = "mati"
	StatusAktif        = "aktif"
	StatusPerluSambung = "perlu_sambung"
)

// AppSetting menyimpan konfigurasi tunggal (ID = 1) di PostgreSQL.
type AppSetting struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// Koneksi SRIKANDI
	SrikandiTokenEnc    string     `gorm:"type:text" json:"-"`
	SrikandiParamJSON   string     `gorm:"type:text" json:"srikandi_param_json"`
	SrikandiStatus      string     `gorm:"size:32;default:mati" json:"srikandi_status"`
	SrikandiLastCheckAt *time.Time `json:"srikandi_last_check_at"`
	SrikandiLastErr     string     `gorm:"type:text" json:"srikandi_last_err"`
	BaselineDone        bool       `gorm:"default:false" json:"baseline_done"`

	// Penjadwalan & Jam Tenang
	Enabled           bool   `gorm:"default:false" json:"enabled"`
	PollIntervalMin   int    `gorm:"default:5" json:"poll_interval_min"`
	QuietHoursEnabled bool   `gorm:"default:true" json:"quiet_hours_enabled"`
	QuietStart        string `gorm:"size:8;default:21:00" json:"quiet_start"`
	QuietEnd          string `gorm:"size:8;default:06:00" json:"quiet_end"`

	// Routing, Filter & Format
	GroupJID                     string `gorm:"column:group_jid;size:128" json:"group_jid"`
	PersonalPhone                string `gorm:"column:personal_phone;size:32" json:"personal_phone"`
	PrivateSendToPersonalEnabled bool   `gorm:"column:private_send_to_personal_enabled;default:true;not null" json:"private_send_to_personal_enabled"`
	PrivateSendToEmployeeEnabled bool   `gorm:"column:private_send_to_employee_enabled;default:false;not null" json:"private_send_to_employee_enabled"`
	AdminPhone                   string `gorm:"column:admin_phone;size:32" json:"admin_phone"`
	SensitiveKeywords            string `gorm:"column:sensitive_keywords;type:text;default:cuti,rahasia,pribadi,mutasi,teguran,pensiun" json:"sensitive_keywords"`
	SendPDFAttachment            bool   `gorm:"column:send_pdf_attachment;default:true" json:"send_pdf_attachment"`
	KopPesan                     string `gorm:"column:kop_pesan;size:128;default:SURAT MASUK SRIKANDI" json:"kop_pesan"`

	UpdatedAt time.Time `json:"updated_at"`
}

func (AppSetting) TableName() string { return "app_settings" }

// ProcessedLetter mencatat surat yang sudah diproses (pencegahan duplikasi & baseline).
type ProcessedLetter struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	SrikandiID string    `gorm:"size:128;uniqueIndex;not null" json:"srikandi_id"`
	NaskahID   string    `gorm:"size:128" json:"naskah_id"`
	NomorSurat string    `gorm:"size:255" json:"nomor_surat"`
	Perihal    string    `gorm:"type:text" json:"perihal"`
	Pengirim   string    `gorm:"size:255" json:"pengirim"`
	Instansi   string    `gorm:"size:255" json:"instansi"`
	Sifat      string    `gorm:"size:64" json:"srikandi_sifat"`
	Route      string    `gorm:"size:32" json:"route"`   // group | personal | baseline
	Status     string    `gorm:"size:32" json:"status"`  // sent | failed | skipped | baseline
	Targets    string    `gorm:"column:targets;type:text" json:"targets"`
	ErrorMsg   string    `gorm:"type:text" json:"error_msg"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

func (ProcessedLetter) TableName() string { return "processed_letters" }

// Employee menyimpan direktori nomor WhatsApp karyawan untuk routing surat privat.
type Employee struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"column:name;size:160;not null" json:"name"`
	Aliases   string    `gorm:"column:aliases;type:text" json:"aliases"`
	WANumber  string    `gorm:"column:wa_number;size:32;not null" json:"wa_number"`
	IsActive  bool      `gorm:"column:is_active;default:true;not null" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Employee) TableName() string { return "employees" }

// ActivityLog mencatat riwayat aktivitas sistem (dipangkas otomatis 500 baris terbaru).
type ActivityLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Waktu     time.Time `gorm:"index" json:"waktu"`
	Sumber    string    `gorm:"size:32" json:"sumber"` // srikandi | wa | system
	Level     string    `gorm:"size:16" json:"level"`  // info | warn | error
	Ringkasan string    `gorm:"type:text" json:"ringkasan"`
}

func (ActivityLog) TableName() string { return "activity_logs" }
