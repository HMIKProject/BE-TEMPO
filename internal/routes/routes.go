package routes

import (
	"github.com/HMIKProject/hmik-corex-backend/internal/handler"
	"github.com/HMIKProject/hmik-corex-backend/internal/middleware"
	"github.com/HMIKProject/hmik-corex-backend/internal/repository"
	"github.com/HMIKProject/hmik-corex-backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	_ "github.com/HMIKProject/hmik-corex-backend/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRoutes mengatur semua pendaftaran jalur API (endpoints)
func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// --- Inisialisasi Layer Clean Architecture ---
	
	// Dashboard 
	dashboardRepo := repository.NewDashboardRepository(db)
	dashboardUsecase := usecase.NewDashboardUsecase(dashboardRepo)
	dashboardHandler := handler.NewDashboardHandler(dashboardUsecase)
	
	// Anggota (Company Profile)
	anggotaRepo := repository.NewAnggotaRepository(db)
	anggotaUsecase := usecase.NewAnggotaUsecase(anggotaRepo)
	anggotaHandler := handler.NewAnggotaHandler(anggotaUsecase)

	// Departemen
	departemenRepo := repository.NewDepartemenRepository(db)
	departemenUsecase := usecase.NewDepartemenUsecase(departemenRepo)
	departemenHandler := handler.NewDepartemenHandler(departemenUsecase)

	// Program Kerja
	prokerRepo := repository.NewProgramKerjaRepository(db)
	prokerUsecase := usecase.NewProgramKerjaUsecase(prokerRepo)
	prokerHandler := handler.NewProgramKerjaHandler(prokerUsecase)

	// Upload (Cloudinary)
	uploadHandler := handler.NewUploadHandler()

	// Admin Slot Akun Pinjam Pakai
	slotRepo := repository.NewSlotRepository(db)
	adminSlotUsecase := usecase.NewAdminSlotUsecase(slotRepo)
	adminSlotHandler := handler.NewAdminSlotHandler(adminSlotUsecase)

	// Auth
	penggunaRepo := repository.NewPenggunaRepository(db)
	authUsecase := usecase.NewAuthUsecase(penggunaRepo, slotRepo)
	authHandler := handler.NewAuthHandler(authUsecase)

	// Admin Buku Induk Anggota (BIA)
	adminBIAUsecase := usecase.NewAdminBIAUsecase(anggotaRepo, slotRepo)
	adminBIAHandler := handler.NewAdminBIAHandler(adminBIAUsecase)

	// Admin Struktur Organisasi & Departemen
	organisasiRepo := repository.NewOrganisasiRepository(db)
	adminOrganisasiUsecase := usecase.NewAdminOrganisasiUsecase(organisasiRepo)
	adminOrganisasiHandler := handler.NewAdminOrganisasiHandler(adminOrganisasiUsecase)

	// Pemira (E-Voting)
	pemiraRepo := repository.NewPemiraRepository(db)
	pemiraUsecase := usecase.NewPemiraUsecase(pemiraRepo)
	pemiraHandler := handler.NewPemiraHandler(pemiraUsecase)

	// Modul Pembelajaran (Learning / Academy UP - BP-03)
	modulRepo := repository.NewModulRepository(db)
	modulUsecase := usecase.NewModulUsecase(modulRepo)
	modulHandler := handler.NewModulHandler(modulUsecase)

	// --- Mendaftarkan Routes ---

	// Endpoint khusus untuk memunculkan halaman website Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	// Grup API Versi 1
	v1 := router.Group("/api/v1")
	{
		// Auth Routes (Login Tipe 1: Pengurus & Admin, Login Tipe 2: Mahasiswa Umum)
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/set-initial-password", authHandler.SetInitialPassword)

			// Student Auth Routes (Login Tipe 2: Mahasiswa Umum Ilkom via OTP)
			studentAuth := authGroup.Group("/student")
			{
				studentAuth.POST("/request-otp", authHandler.StudentRequestOTP)
				studentAuth.POST("/verify-otp", authHandler.StudentVerifyOTP)
				studentAuth.POST("/resend-otp", authHandler.StudentResendOTP)
			}
		}

		// Pemira (E-Voting) Voter Routes
		pemiraGroup := v1.Group("/pemira")
		{
			pemiraAuthGroup := pemiraGroup.Group("/auth")
			{
				pemiraAuthGroup.POST("/request-otp", pemiraHandler.RequestOTP)
				pemiraAuthGroup.POST("/verify-otp", pemiraHandler.VerifyOTP)
				pemiraAuthGroup.POST("/resend-otp", pemiraHandler.ResendOTP)
			}

			pemiraGroup.GET("/kandidat", pemiraHandler.GetActiveCandidates)
			pemiraGroup.GET("/jadwal", pemiraHandler.GetPublicSchedule)
			pemiraGroup.POST("/vote", middleware.VoterMiddleware(), pemiraHandler.CastVote)
		}

		// Endpoint untuk halaman tim Company Profile
		v1.GET("/company-profile/team", anggotaHandler.GetAllAnggota)
		v1.GET("/company-profile/organisasi", adminOrganisasiHandler.GetPublicStrukturOrganisasi)

		// Endpoint untuk Departemen
		v1.GET("/departemen", departemenHandler.GetAllDepartemen)

		// Endpoint untuk Program Kerja (Global, filterable by status/is_unggulan)
		v1.GET("/program-kerja", prokerHandler.GetAllProgramKerja)

		// Endpoint untuk Modul Pembelajaran (Dilindungi LearningAccessMiddleware: Tipe 1 & Tipe 2)
		v1.GET("/learning/modul", middleware.LearningAccessMiddleware(), modulHandler.GetAll)
		v1.GET("/learning/modul/:id", middleware.LearningAccessMiddleware(), modulHandler.GetByID)
		v1.GET("/learning/modul/:id/download", middleware.LearningAccessMiddleware(), modulHandler.Download)

		// Jalur Rute Admin yang Dilindungi Middleware Token JWT & Verifikasi DB (Standar Obsidian)
		adminGroup := v1.Group("/admin")
		adminGroup.Use(middleware.AuthMiddleware(db))
		{
			// Profil Akun Pengguna Aktif (Sidebar & Header Admin)
			adminGroup.GET("/me", authHandler.GetMe)

			dashboardGroup := adminGroup.Group("/dashboard")
			dashboardGroup.Use(middleware.RequireOrgAdmin())
			{
				dashboardGroup.GET("/stats", dashboardHandler.GetDashboardStats)
			}

			// Pemira Monitoring & Management (BPH & Panitia Pemira; Data Pemilih & Pelantikan eksklusif BPH)
			adminPemiraGroup := adminGroup.Group("/pemira")
			{
				// Statistik, Grafik, Manajemen Paslon, dan Pengaturan Acara (BPH + Panitia Pemira)
				adminPemiraGroup.GET("/stats", middleware.RequirePemiraAccess(), pemiraHandler.GetElectionStats)
				adminPemiraGroup.GET("/chart", middleware.RequirePemiraAccess(), pemiraHandler.GetElectionChart)
				adminPemiraGroup.GET("/kandidat", middleware.RequirePemiraAccess(), pemiraHandler.GetCandidatesAdmin)
				adminPemiraGroup.POST("/kandidat", middleware.RequirePemiraAccess(), pemiraHandler.CreateCandidate)
				adminPemiraGroup.PUT("/kandidat/:id", middleware.RequirePemiraAccess(), pemiraHandler.UpdateCandidate)
				adminPemiraGroup.DELETE("/kandidat/:id", middleware.RequirePemiraAccess(), pemiraHandler.DeleteCandidate)
				adminPemiraGroup.GET("/settings", middleware.RequirePemiraAccess(), pemiraHandler.GetElectionSettings)
				adminPemiraGroup.PUT("/settings", middleware.RequirePemiraAccess(), pemiraHandler.UpdateElectionSchedule)
				adminPemiraGroup.POST("/status", middleware.RequirePemiraAccess(), pemiraHandler.UpdateElectionStatus)
				adminPemiraGroup.POST("/new-period", middleware.RequirePemiraAccess(), pemiraHandler.CreateNewPeriod)

				// Data Pemilih, Reset Suara, dan Pelantikan MPIK (Eksklusif BPH — tersembunyi dari Panitia Pemira)
				adminPemiraGroup.GET("/pemilih", middleware.RequireBPH(), pemiraHandler.GetVoters)
				adminPemiraGroup.POST("/pemilih/:id/reset", middleware.RequireBPH(), pemiraHandler.ResetVoter)
				adminPemiraGroup.POST("/reset-kotak-suara", middleware.RequireBPH(), pemiraHandler.ResetKotakSuara)
				adminPemiraGroup.POST("/pelantikan-mpik", middleware.RequireBPH(), pemiraHandler.PelantikanMPIK)
			}

			// Endpoint unggah file gambar admin
			adminGroup.POST("/upload", uploadHandler.UploadImage)

			// Buku Induk Anggota (BIA) (Khusus Pengurus Organisasi)
			anggotaGroup := adminGroup.Group("/anggota")
			anggotaGroup.Use(middleware.RequireOrgAdmin())
			{
				anggotaGroup.GET("", adminBIAHandler.GetAnggotaList)
				anggotaGroup.GET("/:id", adminBIAHandler.GetAnggotaByID)
				anggotaGroup.POST("", adminBIAHandler.CreateAnggota)
				anggotaGroup.PUT("/:id", adminBIAHandler.UpdateAnggota)
				anggotaGroup.DELETE("/:id", adminBIAHandler.DeleteAnggota)
			}

			// Slot Akun Pinjam Pakai (Eksklusif BPH)
			akunGroup := adminGroup.Group("/akun")
			akunGroup.Use(middleware.RequireBPH())
			{
				akunGroup.GET("/slots", adminSlotHandler.GetAccountSlots)
				akunGroup.POST("/assign", adminSlotHandler.AssignSlot)
				akunGroup.POST("/unassign", adminSlotHandler.UnassignSlot)
				akunGroup.POST("/demisioner-massal", adminSlotHandler.DemisionerMassal)
				akunGroup.POST("/:id/reset-password", adminSlotHandler.ResetSlotPassword)
				akunGroup.PUT("/:id/role", adminSlotHandler.UpdateSlotRole)
			}

			// Struktur Organisasi & Departemen (Baca terbuka untuk dropdown Proker/BIA; Ubah eksklusif BPH)
			adminGroup.GET("/organisasi", middleware.RequireOrgAdmin(), adminOrganisasiHandler.GetStrukturOrganisasi)
			adminGroup.POST("/departemen", middleware.RequireBPH(), adminOrganisasiHandler.CreateDepartemen)
			adminGroup.PUT("/departemen/:id", middleware.RequireBPH(), adminOrganisasiHandler.UpdateDepartemen)
			adminGroup.DELETE("/departemen/:id", middleware.RequireBPH(), adminOrganisasiHandler.ArchiveDepartemen)
			adminGroup.POST("/divisi", middleware.RequireBPH(), adminOrganisasiHandler.CreateDivisi)
			adminGroup.PUT("/divisi/:id", middleware.RequireBPH(), adminOrganisasiHandler.UpdateDivisi)

			// Program Kerja Departemen & Divisi (Admin CMS)
			prokerGroup := adminGroup.Group("/program-kerja")
			prokerGroup.Use(middleware.RequireOrgAdmin())
			{
				prokerGroup.GET("", prokerHandler.GetAllProgramKerja)
				prokerGroup.GET("/:id", prokerHandler.GetByID)
				prokerGroup.POST("", prokerHandler.Create)
				prokerGroup.PUT("/:id", prokerHandler.Update)
				prokerGroup.DELETE("/:id", prokerHandler.Delete)
			}

			// Modul Pembelajaran (Eksklusif Academy UP & Super Admin)
			modulGroup := adminGroup.Group("/modul")
			modulGroup.Use(middleware.RequireModulAccess())
			{
				modulGroup.GET("", modulHandler.GetAll)
				modulGroup.GET("/:id", modulHandler.GetByID)
				modulGroup.GET("/:id/download", modulHandler.Download)
				modulGroup.PUT("/folder", modulHandler.RenameFolder)
				modulGroup.POST("", modulHandler.Create)
				modulGroup.PUT("/:id", modulHandler.Update)
				modulGroup.DELETE("/:id", modulHandler.Delete)
				modulGroup.POST("/upload", modulHandler.UploadFile)
			}
		}

		// Rute upload terproteksi JWT (Backward Compatibility)
		v1.POST("/upload", middleware.AuthMiddleware(db), uploadHandler.UploadImage)

		// Rute Kompatibilitas Khusus Dashboard Admin (Terproteksi Middleware JWT)
		dashboardAdminGroup := v1.Group("/dashboard-admin-halaman-utama")
		dashboardAdminGroup.Use(middleware.AuthMiddleware(db), middleware.RequireOrgAdmin())
		{
			dashboardAdminGroup.GET("/ringkasan", dashboardHandler.GetDashboardStats)
			dashboardAdminGroup.GET("/total-anggota-aktif", dashboardHandler.GetTotalAnggotaAktif)
			dashboardAdminGroup.GET("/total-modul", dashboardHandler.GetTotalModul)
			dashboardAdminGroup.GET("/total-program-kerja", dashboardHandler.GetTotalProgramKerja)
			dashboardAdminGroup.GET("/voting-aktif", dashboardHandler.GetVotingAktif)
		}

		// Alias untuk fleksibilitas (Terproteksi Middleware JWT)
		v1.GET("/dashboard", middleware.AuthMiddleware(db), middleware.RequireOrgAdmin(), dashboardHandler.GetDashboardStats)
	}
}
