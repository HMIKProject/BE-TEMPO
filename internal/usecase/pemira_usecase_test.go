package usecase

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/HMIKProject/hmik-corex-backend/internal/entity"
)

type mockPemiraRepo struct {
	pemira      *entity.Pemira
	winner      *entity.Paslon
	kabinets    []entity.Kabinet
	anggotas    map[string]*entity.Anggota
	exceptNIMs  []string
	purgedCount int
}

func (m *mockPemiraRepo) GetActivePemira(ctx context.Context) (*entity.Pemira, error) { return m.pemira, nil }
func (m *mockPemiraRepo) GetPemiraByID(ctx context.Context, idPemira int64) (*entity.Pemira, error) {
	return m.pemira, nil
}
func (m *mockPemiraRepo) GetLatestPemira(ctx context.Context) (*entity.Pemira, error) { return m.pemira, nil }
func (m *mockPemiraRepo) UpdatePemiraStatus(ctx context.Context, idPemira int64, status string) error {
	return nil
}
func (m *mockPemiraRepo) UpdatePemiraSchedule(ctx context.Context, idPemira int64, tahunPeriode, judulPemilihan string, tMulai, tSelesai time.Time) error {
	return nil
}
func (m *mockPemiraRepo) CreatePemira(ctx context.Context, pemira *entity.Pemira) error { return nil }
func (m *mockPemiraRepo) GetPaslonByPemiraID(ctx context.Context, idPemira int64) ([]entity.Paslon, error) {
	return nil, nil
}
func (m *mockPemiraRepo) GetPaslonByID(ctx context.Context, idPaslon int64) (*entity.Paslon, error) {
	return m.winner, nil
}
func (m *mockPemiraRepo) CreatePaslon(ctx context.Context, paslon *entity.Paslon) error { return nil }
func (m *mockPemiraRepo) UpdatePaslon(ctx context.Context, paslon *entity.Paslon) error { return nil }
func (m *mockPemiraRepo) DeletePaslon(ctx context.Context, idPaslon int64) error        { return nil }
func (m *mockPemiraRepo) CountSuaraByPaslon(ctx context.Context, idPaslon int64) (int64, error) {
	return 0, nil
}
func (m *mockPemiraRepo) CreatePemilih(ctx context.Context, pemilih *entity.Pemilih) error { return nil }
func (m *mockPemiraRepo) FindPemilihByNimAndPemira(ctx context.Context, nim string, idPemira int64) (*entity.Pemilih, error) {
	return nil, nil
}
func (m *mockPemiraRepo) UpdateOTP(ctx context.Context, idPemilih int64, otpCode string, expiredAt time.Time) error {
	return nil
}
func (m *mockPemiraRepo) ClearOTP(ctx context.Context, idPemilih int64) error { return nil }
func (m *mockPemiraRepo) GetPemilihList(ctx context.Context, idPemira int64, search string, status *bool, limit, offset int) ([]entity.Pemilih, int64, error) {
	return nil, 0, nil
}
func (m *mockPemiraRepo) ResetPemilihStatus(ctx context.Context, idPemilih int64) error { return nil }
func (m *mockPemiraRepo) CastVote(ctx context.Context, idPemira int64, nim string, idPaslon int64) error {
	return nil
}
func (m *mockPemiraRepo) CountTotalSuara(ctx context.Context, idPemira int64) (int64, error) {
	return 0, nil
}
func (m *mockPemiraRepo) CountSuaraPerPaslon(ctx context.Context, idPemira int64) (map[int64]int64, error) {
	return nil, nil
}
func (m *mockPemiraRepo) CountTotalDPT(ctx context.Context, idPemira int64) (int64, error) {
	return 0, nil
}
func (m *mockPemiraRepo) ResetKotakSuara(ctx context.Context, idPemira int64) error { return nil }
func (m *mockPemiraRepo) GetWinningPaslon(ctx context.Context, idPemira int64) (*entity.Paslon, int64, error) {
	return m.winner, 10, nil
}
func (m *mockPemiraRepo) PromoteKabinet(ctx context.Context, kabinet *entity.Kabinet) error {
	for i := range m.kabinets {
		m.kabinets[i].IsAktif = false
	}
	kabinet.IdKabinet = int64(len(m.kabinets) + 1)
	kabinet.IsAktif = true
	m.kabinets = append(m.kabinets, *kabinet)
	return nil
}
func (m *mockPemiraRepo) UpsertAnggotaBPH(ctx context.Context, nim, nama, jabatan string, angkatan int, foto, periode string) (*entity.Anggota, string, error) {
	cleanNim := strings.TrimSpace(nim)
	if existing, ok := m.anggotas[cleanNim]; ok {
		existing.NamaLengkap = strings.TrimSpace(nama)
		existing.Jabatan = jabatan
		existing.Status = "Pengurus"
		existing.Periode = strings.TrimSpace(periode)
		if foto != "" {
			existing.FotoProfil = foto
		}
		return existing, "ACT-REUSED", nil
	}
	created := &entity.Anggota{
		IdAnggota:   int64(len(m.anggotas) + 1),
		Nim:         cleanNim,
		NamaLengkap: strings.TrimSpace(nama),
		Angkatan:    angkatan,
		Jabatan:     jabatan,
		Status:      "Pengurus",
		Periode:     strings.TrimSpace(periode),
		FotoProfil:  foto,
	}
	m.anggotas[cleanNim] = created
	return created, "ACT-NEW", nil
}
func (m *mockPemiraRepo) DemisionerkanPengurusLama(ctx context.Context, exceptNIMs []string) error {
	m.exceptNIMs = exceptNIMs
	return nil
}
func (m *mockPemiraRepo) PurgeVotersAndVotes(ctx context.Context, idPemira int64) error {
	m.purgedCount++
	return nil
}

func TestPelantikanMPIK_ReelectedDemisionerNoDuplicateAndCabinetSwitch(t *testing.T) {
	repo := &mockPemiraRepo{
		pemira: &entity.Pemira{
			IdPemira:     2,
			TahunPeriode: "2026/2027",
			Status:       "SELESAI",
		},
		kabinets: []entity.Kabinet{
			{IdKabinet: 1, NamaKabinet: "Kabinet Lama", IsAktif: true},
		},
		anggotas: map[string]*entity.Anggota{
			// Kahim sebelumnya sudah didemisionerkan, lalu maju & menang lagi (dengan spasi di NIM paslon)
			"105222001": {
				IdAnggota:   10,
				Nim:         "105222001",
				NamaLengkap: "Akbar",
				Jabatan:     "Ketua Himpunan",
				Status:      "Demisioner",
				Periode:     "2025/2026",
			},
		},
		winner: &entity.Paslon{
			IdPaslon:    1,
			NimKetua:    " 105222001 ",
			NamaKetua:   "Akbar",
			NimWakil:    "105223002",
			NamaWakil:   "Wakil Baru",
			NamaKabinet: "Kabinet Baru",
		},
	}

	uc := NewPemiraUsecase(repo)
	res, err := uc.PelantikanMPIK(context.Background())
	if err != nil {
		t.Fatalf("PelantikanMPIK gagal: %v", err)
	}

	// 1. Pastikan hanya ada 2 anggota (Kahim reused tanpa double + Wakil baru)
	if len(repo.anggotas) != 2 {
		t.Fatalf("Ekspektasi tepat 2 anggota (tidak double), dapat %d", len(repo.anggotas))
	}
	if res.KetuaBaru == nil || res.KetuaBaru.IdAnggota != 10 || res.KetuaBaru.Status != "Pengurus" || res.KetuaBaru.Periode != "2026/2027" {
		t.Errorf("Data Kahim eks-demisioner tidak ter-reuse dengan benar: %+v", res.KetuaBaru)
	}

	// 2. Pastikan kabinet lama langsung nonaktif dan kabinet baru aktif
	if repo.kabinets[0].IsAktif {
		t.Errorf("Kabinet lama harus dinonaktifkan saat kabinet baru naik")
	}
	if !repo.kabinets[1].IsAktif || repo.kabinets[1].NamaKabinet != "Kabinet Baru" {
		t.Errorf("Kabinet baru harus aktif: %+v", repo.kabinets[1])
	}

	// 3. Pastikan NIM yang dikecualikan dari DemisionerkanPengurusLama sudah di-trim
	if len(repo.exceptNIMs) != 2 || repo.exceptNIMs[0] != "105222001" {
		t.Errorf("exceptNIMs tidak ter-trim dengan benar: %+v", repo.exceptNIMs)
	}
}
