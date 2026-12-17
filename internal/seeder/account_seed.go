package seeder

import (
	"log"

	"github.com/HMIKProject/hmik-corex-backend/internal/entity"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedAllRoleAccounts menginisialisasi akun slot jabatan resmi secara aman (tidak menimpa sandi akun yang sudah ada)
func SeedAllRoleAccounts(db *gorm.DB) error {
	return seedRoleAccounts(db, false)
}

// ResetAllRolePasswords menginisialisasi sekaligus mereset seluruh sandi akun slot ke 'qwerqwer' (khusus CLI reset_production)
func ResetAllRolePasswords(db *gorm.DB) error {
	return seedRoleAccounts(db, true)
}

func seedRoleAccounts(db *gorm.DB, overwritePassword bool) error {
	plainPassword := "qwerqwer"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	hashStr := string(hashedPassword)

	pemiraPassword := "pemira2026"
	pemiraHashedPassword, err := bcrypt.GenerateFromPassword([]byte(pemiraPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	pemiraHashStr := string(pemiraHashedPassword)

	// Pastikan master roles tersedia di database
	_ = db.Exec(`
		INSERT INTO roles (id_role, nama_role, deskripsi) VALUES
		(1, 'BPH (Super Administrator)', 'Akses penuh seluruh fitur admin dan tata kelola himpunan'),
		(2, 'Admin Operasional', 'Akses operasional harian Buku Induk Anggota dan Program Kerja'),
		(3, 'Pengurus / Anggota', 'Akses pengguna umum modul pembelajaran'),
		(4, 'Panitia Pemira', 'Akses terbatas hanya ke CMS Voting tanpa akses Data Pemilih')
		ON CONFLICT (id_role) DO UPDATE SET nama_role = EXCLUDED.nama_role, deskripsi = EXCLUDED.deskripsi;
	`).Error

	accounts := []struct {
		Username string
		Email    string
		Jabatan  string
	}{
		// 1. Akun Admin Utama
		{"hmik.admin", "hmik.up@gmail.com", "Super Admin"},

		// 2. BPH (Badan Pengurus Harian)
		{"hmik.kahim.01", "hmik.kahim.01@hmik.com", "Ketua Himpunan"},
		{"hmik.wakahim.01", "hmik.wakahim.01@hmik.com", "Wakil Ketua Himpunan"},
		{"hmik.sekretaris.01", "hmik.sekretaris.01@hmik.com", "Sekretaris 1"},
		{"hmik.sekretaris.02", "hmik.sekretaris.02@hmik.com", "Sekretaris 2"},
		{"hmik.bendahara.01", "hmik.bendahara.01@hmik.com", "Bendahara 1"},
		{"hmik.bendahara.02", "hmik.bendahara.02@hmik.com", "Bendahara 2"},

		// 3. Riset dan Teknologi (Ristek)
		{"hmik.ristek.01", "hmik.ristek.01@hmik.com", "Ketua Departemen Riset dan Teknologi"},
		{"hmik.ristek.02", "hmik.ristek.02@hmik.com", "Sekretaris Departemen Riset dan Teknologi"},
		{"hmik.ristek.inovasi.01", "hmik.ristek.inovasi.01@hmik.com", "Ketua Divisi Riset & Inovasi"},
		{"hmik.ristek.inovasi.02", "hmik.ristek.inovasi.02@hmik.com", "Anggota Divisi Riset & Inovasi"},
		{"hmik.ristek.produk.01", "hmik.ristek.produk.01@hmik.com", "Ketua Divisi Pengembangan Produk"},
		{"hmik.ristek.produk.02", "hmik.ristek.produk.02@hmik.com", "Anggota Divisi Pengembangan Produk"},

		// 4. Media Informasi (Medinfo)
		{"hmik.medinfo.01", "hmik.medinfo.01@hmik.com", "Ketua Departemen Media Informasi"},
		{"hmik.medinfo.02", "hmik.medinfo.02@hmik.com", "Sekretaris Departemen Media Informasi"},
		{"hmik.medinfo.kreatif.01", "hmik.medinfo.kreatif.01@hmik.com", "Ketua Divisi Media Kreatif"},
		{"hmik.medinfo.kreatif.02", "hmik.medinfo.kreatif.02@hmik.com", "Anggota Divisi Media Kreatif"},
		{"hmik.medinfo.pubdok.01", "hmik.medinfo.pubdok.01@hmik.com", "Ketua Divisi Publikasi & Dokumentasi"},
		{"hmik.medinfo.pubdok.02", "hmik.medinfo.pubdok.02@hmik.com", "Anggota Divisi Publikasi & Dokumentasi"},

		// 5. Hubungan External (Humas)
		{"hmik.humas.01", "hmik.humas.01@hmik.com", "Ketua Departemen Hubungan External"},
		{"hmik.humas.02", "hmik.humas.02@hmik.com", "Sekretaris Departemen Hubungan External"},
		{"hmik.humas.pengmas.01", "hmik.humas.pengmas.01@hmik.com", "Ketua Divisi Pengabdian Masyarakat"},
		{"hmik.humas.pengmas.02", "hmik.humas.pengmas.02@hmik.com", "Anggota Divisi Pengabdian Masyarakat"},
		{"hmik.humas.kemitraan.01", "hmik.humas.kemitraan.01@hmik.com", "Ketua Divisi Kemitraan Strategis"},
		{"hmik.humas.kemitraan.02", "hmik.humas.kemitraan.02@hmik.com", "Anggota Divisi Kemitraan Strategis"},

		// 6. Manajemen Internal
		{"hmik.internal.01", "hmik.internal.01@hmik.com", "Ketua Departemen Manajemen Internal"},
		{"hmik.internal.02", "hmik.internal.02@hmik.com", "Sekretaris Departemen Manajemen Internal"},
		{"hmik.internal.msda.01", "hmik.internal.msda.01@hmik.com", "Ketua Divisi MSDA"},
		{"hmik.internal.msda.02", "hmik.internal.msda.02@hmik.com", "Anggota Divisi MSDA"},
		{"hmik.internal.aset.01", "hmik.internal.aset.01@hmik.com", "Ketua Divisi Aset & Perlengkapan"},
		{"hmik.internal.aset.02", "hmik.internal.aset.02@hmik.com", "Anggota Divisi Aset & Perlengkapan"},
		{"hmik.internal.minatbakat.01", "hmik.internal.minatbakat.01@hmik.com", "Ketua Divisi Minat & Bakat Internal"},
		{"hmik.internal.minatbakat.02", "hmik.internal.minatbakat.02@hmik.com", "Anggota Divisi Minat & Bakat Internal"},

		// 7. Academy UP
		{"hmik.academy.01", "hmik.academy.01@hmik.com", "Ketua Departemen Academy UP"},
		{"hmik.academy.02", "hmik.academy.02@hmik.com", "Sekretaris Departemen Academy UP"},
		{"hmik.academy.akademik.01", "hmik.academy.akademik.01@hmik.com", "Ketua Divisi Akademik"},
		{"hmik.academy.akademik.02", "hmik.academy.akademik.02@hmik.com", "Anggota Divisi Akademik"},
		{"hmik.academy.keprofesian.01", "hmik.academy.keprofesian.01@hmik.com", "Ketua Divisi Keprofesian"},
		{"hmik.academy.keprofesian.02", "hmik.academy.keprofesian.02@hmik.com", "Anggota Divisi Keprofesian"},

		// 8. Panitia Pemira (5 Akun Terpisah di luar slot kabinet dengan akses CMS Voting saja)
		{"panitia.pemira.01", "panitia.pemira.01@hmik.com", "Panitia Pemira 01"},
		{"panitia.pemira.02", "panitia.pemira.02@hmik.com", "Panitia Pemira 02"},
		{"panitia.pemira.03", "panitia.pemira.03@hmik.com", "Panitia Pemira 03"},
		{"panitia.pemira.04", "panitia.pemira.04@hmik.com", "Panitia Pemira 04"},
		{"panitia.pemira.05", "panitia.pemira.05@hmik.com", "Panitia Pemira 05"},
	}

	for _, acc := range accounts {
		defaultRole := int64(2)
		accountHash := hashStr
		if acc.Username == "hmik.admin" || acc.Username == "hmik.kahim.01" || acc.Username == "hmik.wakahim.01" ||
			acc.Username == "hmik.sekretaris.01" || acc.Username == "hmik.sekretaris.02" ||
			acc.Username == "hmik.bendahara.01" || acc.Username == "hmik.bendahara.02" {
			defaultRole = int64(1)
		} else if len(acc.Username) >= 15 && acc.Username[:15] == "panitia.pemira." {
			defaultRole = int64(4)
			accountHash = pemiraHashStr
		}

		var existing entity.Pengguna
		res := db.Where("email = ? OR nama_pengguna = ?", acc.Email, acc.Username).First(&existing)
		if res.Error == nil {
			changed := false
			if existing.NamaLengkap == "" {
				existing.NamaLengkap = acc.Jabatan
				changed = true
			}
			if existing.NamaPengguna == "" {
				existing.NamaPengguna = acc.Username
				changed = true
			}
			if existing.Email == "" {
				existing.Email = acc.Email
				changed = true
			}
			if existing.IdPeran == nil {
				existing.IdPeran = &defaultRole
				changed = true
			}
			if overwritePassword {
				existing.Sandi = accountHash
				existing.StatusAktif = true
				changed = true
			}
			if changed {
				if err := db.Save(&existing).Error; err != nil {
					log.Printf("❌ [Seeder] Gagal update akun %s: %v", acc.Username, err)
				} else {
					log.Printf("✅ [Seeder] Berhasil update akun %s", acc.Username)
				}
			}
		} else {
			newAcc := entity.Pengguna{
				NamaLengkap:  acc.Jabatan,
				NamaPengguna: acc.Username,
				Email:        acc.Email,
				Sandi:        accountHash,
				StatusAktif:  true,
				IdPeran:      &defaultRole,
			}
			if err := db.Create(&newAcc).Error; err != nil {
				log.Printf("❌ [Seeder] Gagal insert akun %s: %v", acc.Username, err)
			} else {
				log.Printf("✅ [Seeder] Berhasil insert akun %s", acc.Username)
			}
		}
	}

	if overwritePassword {
		log.Println("✅ [Seeder] Seluruh Akun Slot Jabatan HMIK direset (Slot: 'qwerqwer', Panitia Pemira: 'pemira2026')")
	} else {
		log.Println("✅ [Seeder] Inisialisasi akun slot selesai (akun eksisting & password aman tidak tertimpa)")
	}
	return nil
}
