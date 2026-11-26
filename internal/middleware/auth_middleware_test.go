package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func signTestJWT(claims jwt.MapClaims) string {
	claims["exp"] = time.Now().Add(1 * time.Hour).Unix()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := tok.SignedString([]byte("rahasia_untuk_local_development_saja"))
	return s
}

func runReq(router *gin.Engine, path string, token string) int {
	req, _ := http.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w.Code
}

func TestMiddlewareSecurityAndRBAC(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/admin-only", AuthMiddleware(), func(c *gin.Context) { c.Status(200) })
	r.GET("/bph-only", AuthMiddleware(), RequireBPH(), func(c *gin.Context) { c.Status(200) })
	r.GET("/modul-admin", AuthMiddleware(), RequireModulAccess(), func(c *gin.Context) { c.Status(200) })
	r.GET("/learning-public", LearningAccessMiddleware(), func(c *gin.Context) { c.Status(200) })

	studentTok := signTestJWT(jwt.MapClaims{"id_pengguna": 10, "nim": "105223001", "role": "Mahasiswa"})
	voterTok := signTestJWT(jwt.MapClaims{"nim": "105223001", "id_pemira": 1, "role": "voter"})
	setupTok := signTestJWT(jwt.MapClaims{"id_pengguna": 10, "purpose": "initial_setup"})
	role3Tok := signTestJWT(jwt.MapClaims{"id_pengguna": 10, "id_peran": 3, "nama_pengguna": "mhs"})
	ristekTok := signTestJWT(jwt.MapClaims{"id_pengguna": 11, "id_peran": 2, "nama_pengguna": "hmik.ristek.01"})
	academyTok := signTestJWT(jwt.MapClaims{"id_pengguna": 12, "id_peran": 2, "nama_pengguna": "hmik.academy.01"})
	superAdminTok := signTestJWT(jwt.MapClaims{"id_pengguna": 1, "id_peran": 1, "nama_pengguna": "hmik.admin"})
	kahimTok := signTestJWT(jwt.MapClaims{"id_pengguna": 2, "id_peran": 1, "nama_pengguna": "hmik.kahim.01"})

	if code := runReq(r, "/admin-only", studentTok); code != http.StatusForbidden {
		t.Fatalf("student token on admin route: expected 403, got %d", code)
	}
	if code := runReq(r, "/admin-only", voterTok); code != http.StatusForbidden {
		t.Fatalf("voter token on admin route: expected 403, got %d", code)
	}
	if code := runReq(r, "/learning-public", voterTok); code != http.StatusForbidden {
		t.Fatalf("voter token on learning route: expected 403, got %d", code)
	}
	if code := runReq(r, "/learning-public", studentTok); code != http.StatusOK {
		t.Fatalf("student token on learning route: expected 200, got %d", code)
	}
	if code := runReq(r, "/admin-only", setupTok); code != http.StatusUnauthorized {
		t.Fatalf("setup token on admin route: expected 401, got %d", code)
	}
	if code := runReq(r, "/admin-only", role3Tok); code != http.StatusForbidden {
		t.Fatalf("role 3 on admin route: expected 403, got %d", code)
	}

	if code := runReq(r, "/bph-only", ristekTok); code != http.StatusForbidden {
		t.Fatalf("ristek (role 2) on BPH route: expected 403, got %d", code)
	}
	if code := runReq(r, "/bph-only", kahimTok); code != http.StatusOK {
		t.Fatalf("kahim (role 1) on BPH route: expected 200, got %d", code)
	}

	if code := runReq(r, "/modul-admin", ristekTok); code != http.StatusForbidden {
		t.Fatalf("ristek on modul admin route: expected 403, got %d", code)
	}
	if code := runReq(r, "/modul-admin", kahimTok); code != http.StatusForbidden {
		t.Fatalf("kahim on modul admin route: expected 403, got %d", code)
	}
	if code := runReq(r, "/modul-admin", academyTok); code != http.StatusOK {
		t.Fatalf("academy on modul admin route: expected 200, got %d", code)
	}
	if code := runReq(r, "/modul-admin", superAdminTok); code != http.StatusOK {
		t.Fatalf("hmik.admin on modul admin route: expected 200, got %d", code)
	}
}
