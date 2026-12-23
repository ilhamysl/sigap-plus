package storage

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"go-srikandi/internal/config"
)

const maxActivityLogs = 500

// Store membungkus koneksi PostgreSQL GORM.
type Store struct {
	db *gorm.DB
}

// Open menghubungkan ke PostgreSQL dengan retry startup dan menjalankan AutoMigrate.
func Open(cfg *config.Config) (*Store, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode, cfg.Timezone,
	)

	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= 15; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err == nil {
			sqlDB, sErr := db.DB()
			if sErr == nil && sqlDB.Ping() == nil {
				sqlDB.SetMaxOpenConns(10)
				sqlDB.SetMaxIdleConns(3)
				sqlDB.SetConnMaxLifetime(30 * time.Minute)
				break
			}
		}
		log.Printf("[db] menunggu PostgreSQL (%d/15): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal terhubung ke PostgreSQL: %w", err)
	}

	if err := db.AutoMigrate(&AppSetting{}, &ProcessedLetter{}, &ActivityLog{}, &Employee{}); err != nil {
		return nil, fmt.Errorf("gagal auto-migrate tabel: %w", err)
	}

	s := &Store{db: db}
	if _, err := s.GetSetting(); err != nil {
		return nil, err
	}
	return s, nil
}

// DefaultSetting mengembalikan nilai awal pengaturan.
func DefaultSetting() AppSetting {
	return AppSetting{
		ID:                           1,
		SrikandiStatus:               StatusMati,
		PollIntervalMin:              5,
		QuietHoursEnabled:            true,
		QuietStart:                   "21:00",
		QuietEnd:                     "06:00",
		PrivateSendToPersonalEnabled: true,
		PrivateSendToEmployeeEnabled: false,
		SensitiveKeywords:            "cuti,rahasia,pribadi,mutasi,teguran,pensiun",
		SendPDFAttachment:            true,
		KopPesan:                     "SURAT MASUK SRIKANDI",
	}
}

// GetSetting membaca konfigurasi tunggal (membuat baru bila belum ada).
func (s *Store) GetSetting() (*AppSetting, error) {
	var cfg AppSetting
	err := s.db.First(&cfg, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		cfg = DefaultSetting()
		if err := s.db.Create(&cfg).Error; err != nil {
			return nil, err
		}
		return &cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if cfg.PollIntervalMin <= 0 {
		cfg.PollIntervalMin = 5
	}
	kop := strings.TrimSpace(cfg.KopPesan)
	if kop == "" || strings.EqualFold(kop, "Notifikasi Surat Masuk SRIKANDI") || kop == "Surat Masuk SRIKANDI" {
		cfg.KopPesan = "SURAT MASUK SRIKANDI"
		_ = s.db.Model(&AppSetting{}).Where("id = ?", 1).Update("kop_pesan", cfg.KopPesan).Error
	}
	if strings.TrimSpace(cfg.SensitiveKeywords) == "cuti,rahasia,pribadi,mutasi,teguran" {
		cfg.SensitiveKeywords = "cuti,rahasia,pribadi,mutasi,teguran,pensiun"
		_ = s.db.Model(&AppSetting{}).Where("id = ?", 1).Update("sensitive_keywords", cfg.SensitiveKeywords).Error
	}
	return &cfg, nil
}

// UpdateSetting memperbarui kolom tertentu pada AppSetting ID=1.
func (s *Store) UpdateSetting(fields map[string]any) error {
	if _, err := s.GetSetting(); err != nil {
		return err
	}
	fields["updated_at"] = time.Now()
	return s.db.Model(&AppSetting{}).Where("id = ?", 1).Updates(fields).Error
}

// IsProcessed memeriksa apakah SrikandiID sudah pernah dicatat.
func (s *Store) IsProcessed(srikandiID string) (bool, error) {
	var count int64
	err := s.db.Model(&ProcessedLetter{}).Where("srikandi_id = ?", srikandiID).Count(&count).Error
	return count > 0, err
}

// RecordLetter menyimpan catatan surat yang telah diproses.
func (s *Store) RecordLetter(l *ProcessedLetter) error {
	return s.db.Where(ProcessedLetter{SrikandiID: l.SrikandiID}).Assign(l).FirstOrCreate(l).Error
}

// ListLetters mengembalikan riwayat surat terbaru.
func (s *Store) ListLetters(limit int) ([]ProcessedLetter, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var out []ProcessedLetter
	err := s.db.Order("id DESC").Limit(limit).Find(&out).Error
	return out, err
}

// AddLog menambah log aktivitas dan memangkas baris lama.
func (s *Store) AddLog(sumber, level, ringkasan string) {
	if r := []rune(ringkasan); len(r) > 400 {
		ringkasan = string(r[:400]) + "…"
	}
	_ = s.db.Create(&ActivityLog{
		Waktu:     time.Now(),
		Sumber:    sumber,
		Level:     level,
		Ringkasan: ringkasan,
	}).Error
	_ = s.db.Exec(`DELETE FROM activity_logs WHERE id IN (
		SELECT id FROM activity_logs ORDER BY id DESC OFFSET ?
	)`, maxActivityLogs).Error
}

// ListLogs mengembalikan log aktivitas terbaru.
func (s *Store) ListLogs(limit int) ([]ActivityLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var out []ActivityLog
	err := s.db.Order("id DESC").Limit(limit).Find(&out).Error
	return out, err
}

// ListEmployees mengembalikan semua data karyawan terurut menurut nama.
func (s *Store) ListEmployees() ([]Employee, error) {
	var out []Employee
	err := s.db.Order("LOWER(name) ASC, id ASC").Find(&out).Error
	return out, err
}

// ListActiveEmployees mengembalikan hanya karyawan yang aktif.
func (s *Store) ListActiveEmployees() ([]Employee, error) {
	var out []Employee
	err := s.db.Where("is_active = ?", true).Order("id ASC").Find(&out).Error
	return out, err
}

// CreateEmployee menambahkan data karyawan baru.
func (s *Store) CreateEmployee(emp *Employee) error {
	return s.db.Create(emp).Error
}

// UpdateEmployee memperbarui data karyawan berdasarkan ID.
func (s *Store) UpdateEmployee(id uint, emp *Employee) error {
	res := s.db.Model(&Employee{}).Where("id = ?", id).Updates(map[string]any{
		"name":       emp.Name,
		"aliases":    emp.Aliases,
		"wa_number":  emp.WANumber,
		"is_active":  emp.IsActive,
		"updated_at": time.Now(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return s.db.First(emp, id).Error
}

// DeleteEmployee menghapus data karyawan berdasarkan ID.
func (s *Store) DeleteEmployee(id uint) error {
	res := s.db.Delete(&Employee{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
