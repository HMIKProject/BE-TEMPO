package seeder

import (
	"log"
	"time"

	"github.com/HMIKProject/hmik-corex-backend/internal/entity"
	"gorm.io/gorm"
)

// SyncProductionCleanSlate merapikan master departemen/divisi dan membersihkan data uji coba sekali jalan (idempoten).
// Hanya mengeksekusi reset Clean Slate bila terdeteksi penanda data uji coba agar data production nyata di masa depan aman.
func SyncProductionCleanSlate(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	var dummyCount int64
	var dummyCheck int64
	db.Table("departemen").Where("nama_departemen IN ?", []string{"Media Halal", "Manahemen Internal"}).Count(&dummyCheck)
	dummyCount += dummyCheck
	db.Table("paslon").Where("nama_kabinet ILIKE ? OR nama_kabinet ILIKE ?", "%kan bisa besok%", "%sayap kanan%").Count(&dummyCheck)
	dummyCount += dummyCheck
	db.Table("kabinet").Where("nama_kabinet ILIKE ? OR nama_kabinet ILIKE ? OR nama_kabinet ILIKE ?", "%kan bisa besok%", "%pelakor%", "%kabinet test%").Count(&dummyCheck)
	dummyCount += dummyCheck
	db.Table("program_kerja").Where("nama_proker = ?", "pengejaran dosen").Count(&dummyCheck)
	dummyCount += dummyCheck

	// 1. Selalu pastikan 5 Departemen resmi & 11 Divisi resmi tersedia (aman & idempoten)
	ristekID := ensureDepartemen(db, "Riset dan Teknologi", "Departemen yang berfokus pada pengembangan riset teknologi, inovasi sistem, dan rekayasa perangkat lunak.")
	medinfoID := ensureDepartemen(db, "Media Informasi", "Departemen pengelolaan komunikasi visual, publikasi informasi, dan dokumentasi kegiatan himpunan.")
	humasID := ensureDepartemen(db, "Hubungan External", "Departemen penjembatan relasi himpunan dengan pihak eksternal, alumni, kemitraan, dan pengabdian masyarakat.")
	internalID := ensureInternalDepartemen(db)
	academyID := ensureDepartemen(db, "Academy UP", "Departemen penunjang pengembangan akademik, keprofesian, dan repositori modul belajar mahasiswa Ilmu Komputer.")

	ensureDivisi(db, ristekID, "Riset & Inovasi", "Kajian riset ilmiah, kompetisi teknologi, dan inovasi keilmuan.")
	ensureDivisi(db, ristekID, "Pengembangan Produk", "Perancangan dan pengembangan perangkat lunak serta produk digital himpunan.")
	ensureDivisi(db, medinfoID, "Media Kreatif", "Produksi desain grafis, konten kreatif, dan identitas visual HMIK.")
	ensureDivisi(db, medinfoID, "Publikasi & Dokumentasi", "Pengelolaan media sosial, liputan acara, dan arsip dokumentasi.")
	ensureDivisi(db, humasID, "Kemitraan Strategis", "Menjalin kerja sama strategis dengan institusi, komunitas, dan mitra eksternal.")
	ensureDivisi(db, humasID, "Pengabdian Masyarakat", "Penyelenggaraan program sosial dan pengabdian kepada masyarakat.")
	ensureDivisi(db, internalID, "MSDA", "Manajemen Sumber Daya Anggota dan kaderisasi internal himpunan.")
	ensureDivisi(db, internalID, "Aset & Perlengkapan", "Pengelolaan inventaris, aset, dan logistik himpunan.")
	ensureDivisi(db, internalID, "Minat & Bakat", "Pengembangan potensi non-akademik, olahraga, dan seni mahasiswa.")
	ensureDivisi(db, academyID, "Akademik", "Pendampingan akademik, responsi, dan pengelolaan modul belajar.")
	ensureDivisi(db, academyID, "Keprofesian", "Pengembangan wawasan karir, seminar profesi, dan persiapan dunia kerja.")

	// Pastikan sisa data QA testing (jika ada) dibersihkan, perbaiki typo deskripsi, dan pastikan Proker HMIK-CoreX tersedia saat Clean Slate
	_ = db.Exec("DELETE FROM riwayat_jabatan WHERE nim = ?", "105299999").Error
	_ = db.Exec("DELETE FROM anggota WHERE nim = ?", "105299999").Error
	_ = db.Exec("UPDATE departemen SET deskripsi = REPLACE(deskripsi, 'dengab', 'dengan') WHERE deskripsi LIKE '%dengab%'").Error

	if ristekID > 0 {
		var prokerTotal int64
		db.Model(&entity.ProgramKerja{}).Count(&prokerTotal)
		if prokerTotal == 0 {
			_ = db.Create(&entity.ProgramKerja{
				IdDepartemen: ristekID,
				NamaProker:   "HMIK-CoreX",
				Deskripsi:    "Program kerja unggulan: HMIK-CoreX",
				Foto:         "https://res.cloudinary.com/du9sbnbx9/image/upload/v1791365011/hmik/cp/proker/aibxheziqovxrvtwq0dj.png",
				Status:       "Mendatang",
				IsUnggulan:   true,
			}).Error
		}
	}

	if dummyCount == 0 {
		return nil
	}

	log.Println("🧹 [Sync] Penanda data uji coba terdeteksi; menjalankan Clean Slate & normalisasi master organisasi...")

	// 2. Kosongkan anggota & riwayat uji coba agar siap dimulai murni di kabinet selanjutnya
	_ = db.Exec("DELETE FROM keahlian_anggota").Error
	_ = db.Exec("DELETE FROM minat_riset_anggota").Error
	_ = db.Exec("DELETE FROM riwayat_jabatan").Error
	_ = db.Exec("DELETE FROM anggota").Error

	// Lepaskan status aktivasi sisa pada akun slot tanpa mengubah sandi kustom akun
	_ = db.Model(&entity.Pengguna{}).Where("email LIKE ?", "hmik.%@hmik.com").Updates(map[string]interface{}{
		"kode_aktivasi":         nil,
		"kode_aktivasi_expired": nil,
		"is_first_login":        false,
	}).Error

	// 3. Bersihkan program kerja dummy kecuali HMIK-CoreX, dan pastikan HMIK-CoreX tertaut ke Ristek
	_ = db.Where("LOWER(TRIM(nama_proker)) <> LOWER(?)", "HMIK-CoreX").Delete(&entity.ProgramKerja{}).Error
	if ristekID > 0 {
		var corex entity.ProgramKerja
		if err := db.Where("LOWER(TRIM(nama_proker)) = LOWER(?)", "HMIK-CoreX").First(&corex).Error; err != nil {
			_ = db.Create(&entity.ProgramKerja{
				IdDepartemen: ristekID,
				NamaProker:   "HMIK-CoreX",
				Deskripsi:    "Program kerja unggulan: HMIK-CoreX",
				Foto:         "https://res.cloudinary.com/du9sbnbx9/image/upload/v1791365011/hmik/cp/proker/aibxheziqovxrvtwq0dj.png",
				Status:       "Mendatang",
				IsUnggulan:   true,
			}).Error
		} else {
			_ = db.Model(&corex).Updates(map[string]interface{}{
				"id_departemen": ristekID,
				"id_divisi":     nil,
				"status":        "Mendatang",
				"is_unggulan":   true,
			}).Error
		}
	}

	// 4. Bersihkan baris non-induk & data uji di tabel departemen ("Media Halal", divisi nyasar, dll.)
	officialDepts := []string{"Riset dan Teknologi", "Media Informasi", "Hubungan External", "Manajemen Internal", "Academy UP"}
	_ = db.Where("nama_departemen NOT IN ?", officialDepts).Delete(&entity.Departemen{}).Error

	// 5. Nonaktifkan kabinet uji coba sehingga belum ada kabinet aktif sebelum pelantikan kabinet baru
	_ = db.Model(&entity.Kabinet{}).Where("1 = 1").Update("is_aktif", false).Error
	_ = db.Where("nama_kabinet ILIKE ? OR nama_kabinet ILIKE ? OR nama_kabinet ILIKE ? OR nama_kabinet ILIKE ?",
		"%kan bisa besok%", "%pelakor%", "%kabinet test%", "%malam%").Delete(&entity.Kabinet{}).Error

	// 6. Reset data PEMIRA dummy menjadi 1 sesi DRAFT bersih siap pakai
	_ = db.Exec("DELETE FROM suara").Error
	_ = db.Exec("DELETE FROM pemilih").Error
	_ = db.Exec("DELETE FROM paslon").Error
	_ = db.Exec("DELETE FROM pemira").Error

	now := time.Now().UTC()
	_ = db.Create(&entity.Pemira{
		TahunPeriode:   "2026/2027",
		JudulPemilihan: "Pemilihan Ketua & Wakil Ketua HMIK",
		TanggalMulai:   now,
		TanggalSelesai: now.Add(7 * 24 * time.Hour),
		Status:         "DRAFT",
	}).Error

	log.Println("✅ [Sync] Clean Slate selesai: 5 Departemen + 11 Divisi resmi, Proker HMIK-CoreX, 0 Anggota/Demisioner, PEMIRA DRAFT siap pakai.")
	return nil
}

func ensureInternalDepartemen(db *gorm.DB) int64 {
	var existing entity.Departemen
	if err := db.Where("LOWER(TRIM(nama_departemen)) = LOWER(?)", "Manajemen Internal").First(&existing).Error; err == nil {
		return existing.IdDepartemen
	}
	var typo entity.Departemen
	if err := db.Where("LOWER(TRIM(nama_departemen)) = LOWER(?)", "Manahemen Internal").First(&typo).Error; err == nil {
		typo.NamaDepartemen = "Manajemen Internal"
		typo.Deskripsi = "Departemen pengelola kaderisasi, aset, perlengkapan, dan dinamika internal himpunan."
		typo.StatusAktif = true
		_ = db.Save(&typo).Error
		return typo.IdDepartemen
	}
	return ensureDepartemen(db, "Manajemen Internal", "Departemen pengelola kaderisasi, aset, perlengkapan, dan dinamika internal himpunan.")
}

func ensureDepartemen(db *gorm.DB, nama string, deskripsi string) int64 {
	var dept entity.Departemen
	if err := db.Where("LOWER(TRIM(nama_departemen)) = LOWER(?)", nama).First(&dept).Error; err == nil {
		return dept.IdDepartemen
	}
	dept = entity.Departemen{
		NamaDepartemen: nama,
		Deskripsi:      deskripsi,
		StatusAktif:    true,
	}
	_ = db.Create(&dept).Error
	return dept.IdDepartemen
}

func ensureDivisi(db *gorm.DB, idDept int64, nama string, deskripsi string) {
	if idDept <= 0 {
		return
	}
	var count int64
	db.Model(&entity.DivisiDepartemen{}).
		Where("id_departemen = ? AND LOWER(TRIM(nama_divisi)) = LOWER(?)", idDept, nama).
		Count(&count)
	if count == 0 {
		_ = db.Create(&entity.DivisiDepartemen{
			IdDepartemen: idDept,
			NamaDivisi:   nama,
			Deskripsi:    deskripsi,
			StatusAktif:  true,
		}).Error
	}
}
