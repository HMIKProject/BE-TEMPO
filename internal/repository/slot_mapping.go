package repository

import (
	"strings"

	"github.com/HMIKProject/hmik-corex-backend/internal/entity"
	"gorm.io/gorm"
)

// SlotOrgMapping mendefinisikan relasi struktural sebuah slot akun dengan struktur organisasi HMIK
type SlotOrgMapping struct {
	Jabatan        string `json:"jabatan"`
	IdDepartemen   *int64 `json:"id_departemen,omitempty"`
	NamaDepartemen string `json:"nama_departemen,omitempty"`
	IdDivisi       *int64 `json:"id_divisi,omitempty"`
	NamaDivisi     string `json:"nama_divisi,omitempty"`
}

// ResolveSlotOrgMapping memetakan slot akun lalu mencocokkan ID Departemen & Divisi secara dinamis dari DB aktif
func ResolveSlotOrgMapping(db *gorm.DB, username string, fullName string) SlotOrgMapping {
	mapping := GetSlotOrgMapping(username, fullName)
	if db == nil || mapping.NamaDepartemen == "" {
		return mapping
	}

	var dept entity.Departemen
	if err := db.Where("LOWER(TRIM(nama_departemen)) = LOWER(?)", mapping.NamaDepartemen).First(&dept).Error; err == nil && dept.IdDepartemen > 0 {
		deptID := dept.IdDepartemen
		mapping.IdDepartemen = &deptID

		if mapping.NamaDivisi != "" {
			var div entity.DivisiDepartemen
			if err := db.Where("id_departemen = ? AND LOWER(TRIM(nama_divisi)) = LOWER(?)", deptID, mapping.NamaDivisi).First(&div).Error; err == nil && div.IdDivisi > 0 {
				divID := div.IdDivisi
				mapping.IdDivisi = &divID
			} else {
				mapping.IdDivisi = nil
			}
		} else {
			mapping.IdDivisi = nil
		}
	} else {
		mapping.IdDepartemen = nil
		mapping.IdDivisi = nil
	}

	return mapping
}

// GetSlotOrgMapping memetakan slot akun secara deterministik ke nama Jabatan, Departemen, dan Divisi resmi (tanpa hardcode ID)
func GetSlotOrgMapping(username string, fullName string) SlotOrgMapping {
	u := strings.ToLower(strings.TrimSpace(username))

	switch {
	// BPH (Badan Pengurus Harian)
	case strings.HasPrefix(u, "hmik.kahim"):
		return SlotOrgMapping{Jabatan: "Ketua Himpunan"}
	case strings.HasPrefix(u, "hmik.wakahim"):
		return SlotOrgMapping{Jabatan: "Wakil Ketua Himpunan"}
	case u == "hmik.sekretaris.01":
		return SlotOrgMapping{Jabatan: "Sekretaris 1"}
	case u == "hmik.sekretaris.02":
		return SlotOrgMapping{Jabatan: "Sekretaris 2"}
	case u == "hmik.bendahara.01":
		return SlotOrgMapping{Jabatan: "Bendahara 1"}
	case u == "hmik.bendahara.02":
		return SlotOrgMapping{Jabatan: "Bendahara 2"}

	// Riset dan Teknologi
	case u == "hmik.ristek.01":
		return SlotOrgMapping{Jabatan: "Ketua Departemen Riset dan Teknologi", NamaDepartemen: "Riset dan Teknologi"}
	case u == "hmik.ristek.02":
		return SlotOrgMapping{Jabatan: "Sekretaris Departemen Riset dan Teknologi", NamaDepartemen: "Riset dan Teknologi"}
	case u == "hmik.ristek.inovasi.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Riset & Inovasi", NamaDepartemen: "Riset dan Teknologi", NamaDivisi: "Riset & Inovasi"}
	case u == "hmik.ristek.inovasi.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Riset & Inovasi", NamaDepartemen: "Riset dan Teknologi", NamaDivisi: "Riset & Inovasi"}
	case u == "hmik.ristek.produk.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Pengembangan Produk", NamaDepartemen: "Riset dan Teknologi", NamaDivisi: "Pengembangan Produk"}
	case u == "hmik.ristek.produk.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Pengembangan Produk", NamaDepartemen: "Riset dan Teknologi", NamaDivisi: "Pengembangan Produk"}

	// Media Informasi
	case u == "hmik.medinfo.01":
		return SlotOrgMapping{Jabatan: "Ketua Departemen Media Informasi", NamaDepartemen: "Media Informasi"}
	case u == "hmik.medinfo.02":
		return SlotOrgMapping{Jabatan: "Sekretaris Departemen Media Informasi", NamaDepartemen: "Media Informasi"}
	case u == "hmik.medinfo.kreatif.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Media Kreatif", NamaDepartemen: "Media Informasi", NamaDivisi: "Media Kreatif"}
	case u == "hmik.medinfo.kreatif.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Media Kreatif", NamaDepartemen: "Media Informasi", NamaDivisi: "Media Kreatif"}
	case u == "hmik.medinfo.pubdok.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Publikasi & Dokumentasi", NamaDepartemen: "Media Informasi", NamaDivisi: "Publikasi & Dokumentasi"}
	case u == "hmik.medinfo.pubdok.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Publikasi & Dokumentasi", NamaDepartemen: "Media Informasi", NamaDivisi: "Publikasi & Dokumentasi"}

	// Hubungan External
	case u == "hmik.humas.01":
		return SlotOrgMapping{Jabatan: "Ketua Departemen Hubungan External", NamaDepartemen: "Hubungan External"}
	case u == "hmik.humas.02":
		return SlotOrgMapping{Jabatan: "Sekretaris Departemen Hubungan External", NamaDepartemen: "Hubungan External"}
	case u == "hmik.humas.kemitraan.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Kemitraan Strategis", NamaDepartemen: "Hubungan External", NamaDivisi: "Kemitraan Strategis"}
	case u == "hmik.humas.kemitraan.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Kemitraan Strategis", NamaDepartemen: "Hubungan External", NamaDivisi: "Kemitraan Strategis"}
	case u == "hmik.humas.pengmas.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Pengabdian Masyarakat", NamaDepartemen: "Hubungan External", NamaDivisi: "Pengabdian Masyarakat"}
	case u == "hmik.humas.pengmas.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Pengabdian Masyarakat", NamaDepartemen: "Hubungan External", NamaDivisi: "Pengabdian Masyarakat"}

	// Manajemen Internal
	case u == "hmik.internal.01":
		return SlotOrgMapping{Jabatan: "Ketua Departemen Manajemen Internal", NamaDepartemen: "Manajemen Internal"}
	case u == "hmik.internal.02":
		return SlotOrgMapping{Jabatan: "Sekretaris Departemen Manajemen Internal", NamaDepartemen: "Manajemen Internal"}
	case u == "hmik.internal.msda.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi MSDA", NamaDepartemen: "Manajemen Internal", NamaDivisi: "MSDA"}
	case u == "hmik.internal.msda.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi MSDA", NamaDepartemen: "Manajemen Internal", NamaDivisi: "MSDA"}
	case u == "hmik.internal.aset.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Aset & Perlengkapan", NamaDepartemen: "Manajemen Internal", NamaDivisi: "Aset & Perlengkapan"}
	case u == "hmik.internal.aset.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Aset & Perlengkapan", NamaDepartemen: "Manajemen Internal", NamaDivisi: "Aset & Perlengkapan"}
	case u == "hmik.internal.minatbakat.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Minat & Bakat Internal", NamaDepartemen: "Manajemen Internal", NamaDivisi: "Minat & Bakat"}
	case u == "hmik.internal.minatbakat.02", u == "hmik.human.01":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Minat & Bakat Internal", NamaDepartemen: "Manajemen Internal", NamaDivisi: "Minat & Bakat"}

	// Academy UP
	case u == "hmik.academy.01":
		return SlotOrgMapping{Jabatan: "Ketua Departemen Academy UP", NamaDepartemen: "Academy UP"}
	case u == "hmik.academy.02":
		return SlotOrgMapping{Jabatan: "Sekretaris Departemen Academy UP", NamaDepartemen: "Academy UP"}
	case u == "hmik.academy.akademik.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Akademik", NamaDepartemen: "Academy UP", NamaDivisi: "Akademik"}
	case u == "hmik.academy.akademik.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Akademik", NamaDepartemen: "Academy UP", NamaDivisi: "Akademik"}
	case u == "hmik.academy.keprofesian.01":
		return SlotOrgMapping{Jabatan: "Ketua Divisi Keprofesian", NamaDepartemen: "Academy UP", NamaDivisi: "Keprofesian"}
	case u == "hmik.academy.keprofesian.02":
		return SlotOrgMapping{Jabatan: "Anggota Divisi Keprofesian", NamaDepartemen: "Academy UP", NamaDivisi: "Keprofesian"}

	default:
		j := fullName
		if j == "" {
			j = username
		}
		return SlotOrgMapping{Jabatan: j}
	}
}
