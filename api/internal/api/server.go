// Package api is the Go Fiber port of the Next.js Server Actions (src/lib/actions) and their queries.
// It talks to the same SQLite file and understands the same sessions, so both can run side by side.
package api

import (
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/gorm"
)

type Server struct {
	db  *gorm.DB
	cfg Config

	loginMu       sync.Mutex
	loginAttempts map[string]loginAttempt
}

type Config struct {
	// AllowedOrigins is a comma-separated CORS origin list; empty disables CORS (same-origin / reverse proxy).
	AllowedOrigins string
	// WhatsAppAPIBase overrides the Meta Graph API address (local fake server for tests only).
	WhatsAppAPIBase string
}

func NewServer(db *gorm.DB, cfg Config) *Server {
	return &Server{db: db, cfg: cfg, loginAttempts: map[string]loginAttempt{}}
}

// ---------- errors ----------

// apiError is the JSON body of every non-2xx response. Validation failures (422) carry fieldErrors/formErrors,
// the same shape Conform produced for the Next.js forms.
type apiError struct {
	Message     string              `json:"message,omitempty"`
	FormErrors  []string            `json:"formErrors,omitempty"`
	FieldErrors map[string][]string `json:"fieldErrors,omitempty"`
}

func fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(apiError{Message: message})
}

// validation collects form and field errors for one request.
type validation struct {
	fields map[string][]string
	form   []string
}

func newValidation() *validation { return &validation{fields: map[string][]string{}} }

func (v *validation) field(name, msg string) {
	if msg != "" {
		v.fields[name] = append(v.fields[name], msg)
	}
}
func (v *validation) formError(msg string) { v.form = append(v.form, msg) }
func (v *validation) ok() bool             { return len(v.fields) == 0 && len(v.form) == 0 }
func (v *validation) has(name string) bool { return len(v.fields[name]) > 0 }

func (v *validation) respond(c *fiber.Ctx) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(apiError{FormErrors: v.form, FieldErrors: v.fields})
}

func formFail(c *fiber.Ctx, msg string) error {
	v := newValidation()
	v.formError(msg)
	return v.respond(c)
}

func errorHandler(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return fail(c, fe.Code, fe.Message)
	}
	log.Printf("ERROR %s %s: %v", c.Method(), c.Path(), err)
	return fail(c, fiber.StatusInternalServerError, "Beklenmeyen bir hata oluştu.")
}

func parseBody(c *fiber.Ctx, out any) error {
	if err := c.BodyParser(out); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Geçersiz istek gövdesi.")
	}
	return nil
}

func idParam(c *fiber.Ctx, name string) (int64, error) {
	n, err := c.ParamsInt(name)
	if err != nil || n <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "Geçersiz kimlik.")
	}
	return int64(n), nil
}

// ---------- routes ----------

func (s *Server) App() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "ogrenci-takip-api",
		ErrorHandler: errorHandler,
		BodyLimit:    1 << 20,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second, // bulk WhatsApp sends run inside one request
	})
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{Format: "${time} ${status} ${method} ${path} ${latency}\n"}))
	if s.cfg.AllowedOrigins != "" {
		app.Use(cors.New(cors.Config{
			AllowOrigins:     s.cfg.AllowedOrigins,
			AllowCredentials: true,
			AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		}))
	}

	app.Get("/healthz", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })

	v1 := app.Group("/api/v1")

	// Public: first-run setup and login.
	auth := v1.Group("/auth")
	auth.Get("/status", s.authStatus)
	auth.Post("/setup", s.completeSetup)
	auth.Post("/login", s.logIn)

	// Everything below needs a signed-in user (Server Actions' requireUser()).
	user := v1.Group("", s.requireUser)
	user.Post("/auth/logout", s.logOut)
	user.Get("/auth/me", s.me)
	user.Put("/auth/password", s.changePassword)

	user.Get("/periods/active", s.getActivePeriodHandler)
	user.Get("/classrooms", s.listClassroomsHandler)
	user.Get("/subjects", s.listSubjectsHandler)
	user.Get("/schools", s.listSchoolsHandler)

	user.Get("/dashboard", s.dashboard)
	user.Get("/classrooms/:id/students", s.listClassroomStudentsHandler)
	user.Get("/classrooms/:id/attendance", s.getAttendanceHandler)
	user.Put("/classrooms/:id/attendance/:date", s.saveAttendance)
	user.Get("/attendance/absent", s.listAbsentHandler)

	user.Get("/students/:id", s.getStudentHandler)

	user.Get("/lessons", s.listLessonLogsHandler)
	user.Post("/lessons", s.saveLessonLog)
	user.Put("/lessons/:id", s.saveLessonLog)
	user.Delete("/lessons/:id", s.deleteLessonLog)

	user.Post("/announcements", s.saveAnnouncement)

	user.Post("/notifications/absence-whatsapp", s.sendAbsenceWhatsApp)
	user.Post("/notifications/bulk-whatsapp", s.sendBulkWhatsApp)
	user.Post("/notifications/sms-opened", s.recordSmsOpened)
	user.Get("/notifications/status", s.notificationStatus)
	user.Get("/notifications/bulk-source", s.bulkSource)

	// Admin only (requireAdmin()).
	admin := v1.Group("", s.requireUser, s.requireAdmin)
	admin.Get("/institution", s.getInstitution)
	admin.Put("/institution", s.saveInstitutionName)
	admin.Get("/overview", s.overview)

	admin.Get("/users", s.listUsersHandler)
	admin.Post("/users", s.saveUser)
	admin.Put("/users/:id", s.saveUser)

	admin.Post("/classrooms", s.saveClassroom)
	admin.Put("/classrooms/:id", s.saveClassroom)
	admin.Delete("/classrooms/:id", s.deleteClassroom)

	admin.Post("/subjects", s.addSubject)
	admin.Post("/subjects/samples", s.addSampleSubjects)
	admin.Delete("/subjects/:id", s.deleteSubject)

	admin.Get("/periods", s.listPeriodsHandler)
	admin.Put("/periods/active", s.updatePeriod)
	admin.Post("/periods/rollover", s.rollOverToNewPeriod)

	admin.Put("/schools/:id", s.renameSchool)
	admin.Post("/schools/:id/merge", s.mergeSchool)
	admin.Delete("/schools/:id", s.deleteSchool)

	admin.Get("/students", s.listStudentStatusesHandler)
	admin.Post("/students", s.saveStudent)
	admin.Put("/students/:id", s.saveStudent)
	admin.Post("/students/:id/toggle-active", s.setStudentActive)
	admin.Post("/students/:id/guardians", s.saveGuardian)
	admin.Put("/students/:id/guardians/:guardianId", s.saveGuardian)
	admin.Delete("/students/:id/guardians/:guardianId", s.removeGuardian)

	admin.Get("/whatsapp", s.getWhatsAppSettings)
	admin.Put("/whatsapp", s.saveWhatsAppSettings)
	admin.Delete("/whatsapp", s.removeWhatsAppSettings)
	admin.Post("/whatsapp/test", s.testWhatsAppConnection)

	app.Use(func(c *fiber.Ctx) error {
		if strings.HasPrefix(c.Path(), "/api/") {
			return fail(c, fiber.StatusNotFound, "Bulunamadı.")
		}
		return fiber.ErrNotFound
	})
	return app
}
