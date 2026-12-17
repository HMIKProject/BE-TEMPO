package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/HMIKProject/hmik-corex-backend/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

func claimToInt64(val interface{}) (int64, bool) {
	switch v := val.(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}

// AuthMiddleware adalah satpam penjaga gerbang yang memastikan user memiliki token admin valid, aktif, dan belum dicabut
func AuthMiddleware(dbs ...*gorm.DB) gin.HandlerFunc {
	var db *gorm.DB
	if len(dbs) > 0 {
		db = dbs[0]
	}

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Akses Ditolak: Token JWT tidak ditemukan", nil))
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "rahasia_untuk_local_development_saja"
		}

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, http.ErrAbortHandler
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Akses Ditolak: Token tidak valid atau sudah kadaluarsa", nil))
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Akses Ditolak: Klaim token tidak valid", nil))
			c.Abort()
			return
		}

		// Tolak keras token mahasiswa (/learning) maupun token bilik suara PEMIRA (/pemira)
		if roleStr, exists := claims["role"].(string); exists && (roleStr == "Mahasiswa" || roleStr == "voter") {
			c.JSON(http.StatusForbidden, utils.BuildFailResponse("Akses Ditolak: Token ini tidak memiliki hak akses Admin CMS", nil))
			c.Abort()
			return
		}
		if purpose, exists := claims["purpose"].(string); exists && purpose == "initial_setup" {
			c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Akses Ditolak: Selesaikan pengaturan kata sandi terlebih dahulu", nil))
			c.Abort()
			return
		}

		idPengguna, okID := claimToInt64(claims["id_pengguna"])
		if !okID || idPengguna <= 0 {
			c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Akses Ditolak: Identitas pengguna tidak valid", nil))
			c.Abort()
			return
		}

		idPeran, _ := claimToInt64(claims["id_peran"])
		namaPengguna, _ := claims["nama_pengguna"].(string)

		// Verifikasi live terhadap database: cek status_aktif, token_version (pencabutan instan), & id_peran aktual
		if db != nil {
			var userRow struct {
				IdPeran      *int64
				NamaPengguna string
				StatusAktif  bool
				TokenVersion int
			}
			if err := db.Table("pengguna").
				Select("id_peran, nama_pengguna, status_aktif, token_version").
				Where("id_pengguna = ?", idPengguna).
				First(&userRow).Error; err != nil {
				c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Akses Ditolak: Akun pengguna tidak ditemukan", nil))
				c.Abort()
				return
			}
			if !userRow.StatusAktif {
				c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Akses Ditolak: Akun Anda telah dinonaktifkan", nil))
				c.Abort()
				return
			}
			if tvClaim, hasTV := claimToInt64(claims["token_version"]); hasTV && int(tvClaim) != userRow.TokenVersion {
				c.JSON(http.StatusUnauthorized, utils.BuildFailResponse("Sesi login Anda telah dicabut (pergantian sandi atau status demisioner). Silakan login kembali.", nil))
				c.Abort()
				return
			}
			if userRow.IdPeran != nil {
				idPeran = *userRow.IdPeran
			}
			namaPengguna = userRow.NamaPengguna
		}

		// Role 1 (BPH/SuperAdmin), Role 2 (Admin Operasional), dan Role 4 (Panitia Pemira) diizinkan masuk Admin CMS
		if idPeran != 1 && idPeran != 2 && idPeran != 4 {
			c.JSON(http.StatusForbidden, utils.BuildFailResponse("Akses Ditolak: Peran akun tidak diizinkan mengakses Admin CMS", nil))
			c.Abort()
			return
		}

		c.Set("id_pengguna", idPengguna)
		c.Set("id_peran", idPeran)
		c.Set("nama_pengguna", namaPengguna)
		c.Next()
	}
}

func requireRoleIDs(errMsg string, allowedRoles ...int64) gin.HandlerFunc {
	allowed := make(map[int64]bool, len(allowedRoles))
	for _, id := range allowedRoles {
		allowed[id] = true
	}
	return func(c *gin.Context) {
		val, exists := c.Get("id_peran")
		roleID, ok := claimToInt64(val)
		if !exists || !ok || !allowed[roleID] {
			c.JSON(http.StatusForbidden, utils.BuildFailResponse(errMsg, nil))
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireBPH membatasi endpoint sensitif (Data Pemilih, Slot Akun, Pelantikan, Struktur Organisasi) eksklusif untuk BPH (id_peran = 1)
func RequireBPH() gin.HandlerFunc {
	return requireRoleIDs("Akses Terbatas: Fitur ini hanya dapat diakses oleh pengurus BPH / Super Admin", 1)
}

// RequireOrgAdmin membatasi Dashboard, BIA, Proker, dan Struktur Organisasi untuk pengurus organisasi (id_peran = 1 atau 2)
func RequireOrgAdmin() gin.HandlerFunc {
	return requireRoleIDs("Akses Terbatas: Fitur ini hanya dapat diakses oleh pengurus organisasi HMIK", 1, 2)
}

// RequirePemiraAccess membatasi CMS Voting (statistik, kandidat, pengaturan) untuk BPH (1) dan Panitia Pemira (4)
func RequirePemiraAccess() gin.HandlerFunc {
	return requireRoleIDs("Akses Terbatas: CMS Voting hanya dapat diakses oleh BPH atau Panitia Pemira", 1, 4)
}

// RequireModulAccess membatasi Manajemen Modul khusus untuk Departemen Academy UP dan akun Super Admin (hmik.admin)
func RequireModulAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("nama_pengguna")
		username, _ := val.(string)
		u := strings.ToLower(strings.TrimSpace(username))

		if !exists || (u != "hmik.admin" && !strings.HasPrefix(u, "hmik.academy.")) {
			c.JSON(http.StatusForbidden, utils.BuildFailResponse("Akses Terbatas: Manajemen Modul hanya dapat diakses oleh Departemen Academy UP atau Super Admin", nil))
			c.Abort()
			return
		}
		c.Next()
	}
}
