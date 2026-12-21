package api

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ---------- lesson logs ----------

type lessonBody struct {
	Date           string `json:"date"`
	ClassroomID    int64  `json:"classroomId"`
	SubjectID      int64  `json:"subjectId"`
	LessonNumber   int    `json:"lessonNumber"`
	Topic          string `json:"topic"`
	Notes          string `json:"notes"`
	Homework       string `json:"homework"`
	NotifyHomework bool   `json:"notifyHomework"`
}

func (s *Server) canEditLessonLog(u *User, id int64) bool {
	var l LessonLogRecord
	if err := s.db.First(&l, id).Error; err != nil {
		return false
	}
	return isClassroomActive(s.db, l.ClassroomID) && (u.isAdmin() || l.TeacherID == u.ID)
}

func (s *Server) saveLessonLog(c *fiber.Ctx) error {
	u := userOf(c)
	var id int64
	if c.Params("id") != "" {
		var err error
		if id, err = idParam(c, "id"); err != nil {
			return err
		}
		if !s.canEditLessonLog(u, id) {
			return formFail(c, "Bu kaydı yalnızca dersi giren öğretmen veya yönetici düzenleyebilir.")
		}
	}
	var b lessonBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	b.Topic, b.Notes, b.Homework = strings.TrimSpace(b.Topic), strings.TrimSpace(b.Notes), strings.TrimSpace(b.Homework)

	v := newValidation()
	if !isValidDate(b.Date) || b.Date > today() {
		v.field("date", "Geçerli bir tarih seçin (ileri tarih olamaz).")
	}
	if b.ClassroomID <= 0 || !isClassroomActive(s.db, b.ClassroomID) {
		v.field("classroomId", "Sınıf seçin.")
	} else if !u.isAdmin() {
		// A teacher can log lessons only for classes they can see.
		if ok, err := canAccessClassroom(s.db, u, b.ClassroomID); err != nil {
			return err
		} else if !ok {
			v.field("classroomId", "Sınıf seçin.")
		}
	}
	if b.SubjectID <= 0 || !exists(s.db, "SELECT id FROM subjects WHERE id = ?", b.SubjectID) {
		v.field("subjectId", "Ders seçin.")
	}
	if b.LessonNumber < 1 || b.LessonNumber > 8 {
		v.field("lessonNumber", "Ders saatini seçin.")
	}
	if b.Topic == "" {
		v.field("topic", "İşlenen konuyu girin.")
	} else if runeLen(b.Topic) > 120 {
		v.field("topic", "En fazla 120 karakter.")
	}
	if runeLen(b.Notes) > 1000 {
		v.field("notes", "En fazla 1000 karakter.")
	}
	if runeLen(b.Homework) > 500 {
		v.field("homework", "En fazla 500 karakter.")
	}
	if !v.has("date") && !v.has("lessonNumber") && !v.has("classroomId") &&
		exists(s.db, "SELECT id FROM lesson_logs WHERE class_id = ? AND date = ? AND lesson_number = ? AND id != ?", b.ClassroomID, b.Date, b.LessonNumber, id) {
		v.field("lessonNumber", "Bu sınıfın bu ders saati için kayıt zaten var.")
	}
	if !v.ok() {
		return v.respond(c)
	}

	nilIfEmpty := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	rec := LessonLogRecord{ClassroomID: b.ClassroomID, SubjectID: b.SubjectID, Date: b.Date, LessonNumber: b.LessonNumber,
		Topic: b.Topic, Notes: nilIfEmpty(b.Notes), Homework: nilIfEmpty(b.Homework)}
	if id != 0 {
		err := s.db.Model(&LessonLogRecord{}).Where("id = ?", id).Updates(map[string]any{
			"class_id": rec.ClassroomID, "subject_id": rec.SubjectID, "date": rec.Date, "lesson_number": rec.LessonNumber,
			"topic": rec.Topic, "notes": rec.Notes, "homework": rec.Homework}).Error
		if err != nil {
			return err
		}
		rec.ID = id
	} else {
		rec.TeacherID = u.ID
		if err := s.db.Create(&rec).Error; err != nil {
			return err
		}
	}
	// With homework and the teacher's consent the client moves on to the parent notification step.
	status := fiber.StatusOK
	if id == 0 {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(fiber.Map{"id": rec.ID, "notifyHomework": b.Homework != "" && b.NotifyHomework})
}

func (s *Server) deleteLessonLog(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	if !s.canEditLessonLog(userOf(c), id) {
		return fail(c, fiber.StatusForbidden, "Bu kaydı silemezsiniz.")
	}
	if err := s.db.Delete(&LessonLogRecord{}, id).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

// ---------- attendance ----------

type attendanceBody struct {
	// Records maps a student id to present|absent|late|excused; a missing or unknown value counts as present.
	Records map[string]string `json:"records"`
}

func (s *Server) saveAttendance(c *fiber.Ctx) error {
	u := userOf(c)
	classroomID, err := idParam(c, "id")
	if err != nil {
		return err
	}
	date := c.Params("date")
	ok, err := canAccessClassroom(s.db, u, classroomID)
	if err != nil {
		return err
	}
	if !ok {
		return formFail(c, "Bu sınıfın yoklamasını yalnızca sınıf öğretmeni veya yönetici alabilir.")
	}
	if !isClassroomActive(s.db, classroomID) {
		return formFail(c, "Arşivdeki dönemin sınıflarına yoklama girilemez.")
	}
	earliest := today()
	if u.isAdmin() {
		earliest = addDays(today(), -30)
	}
	if !isValidDate(date) || date > today() || date < earliest {
		return formFail(c, "Bu tarih için yoklama alınamaz.")
	}
	var b attendanceBody
	if err := parseBody(c, &b); err != nil {
		return err
	}

	students, err := listClassroomStudents(s.db, classroomID, false)
	if err != nil {
		return err
	}
	absent := 0
	err = s.db.Transaction(func(tx *gorm.DB) error {
		for _, st := range students {
			status := b.Records[strconv.FormatInt(st.ID, 10)]
			if !attendanceStatuses[status] {
				status = "present"
			}
			if status == "absent" {
				absent++
			}
			rec := AttendanceRecord{StudentID: st.ID, Date: date, Status: status, RecordedBy: &u.ID}
			err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "student_id"}, {Name: "date"}},
				DoUpdates: clause.Assignments(map[string]any{
					"status": status, "recorded_by": u.ID, "recorded_at": gorm.Expr("datetime('now','localtime')")}),
			}).Create(&rec).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	// With absentees the client moves on to the absence notification step.
	return c.JSON(fiber.Map{"ok": true, "absentCount": absent})
}

// ---------- announcements ----------

type announcementBody struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// ClassroomIDs holds class ids as strings; an admin may include "all" for an institution-wide announcement.
	ClassroomIDs []string `json:"classroomIds"`
}

func (s *Server) saveAnnouncement(c *fiber.Ctx) error {
	u := userOf(c)
	var b announcementBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	b.Title, b.Body = strings.TrimSpace(b.Title), strings.TrimSpace(b.Body)
	v := newValidation()
	if b.Title == "" {
		v.field("title", "Başlık girin.")
	} else if runeLen(b.Title) > 80 {
		v.field("title", "En fazla 80 karakter.")
	}
	if b.Body == "" {
		v.field("body", "Mesaj girin.")
	} else if runeLen(b.Body) > 1000 {
		v.field("body", "En fazla 1000 karakter.")
	}

	wide := false
	allowed := map[int64]bool{}
	authorized, err := listAuthorizedClassrooms(s.db, u)
	if err != nil {
		return err
	}
	for _, cl := range authorized {
		allowed[cl.ID] = true
	}
	var targets []int64
	for _, raw := range b.ClassroomIDs {
		if raw == "all" && u.isAdmin() {
			wide = true
		} else if n, err := strconv.ParseInt(raw, 10, 64); err == nil && allowed[n] {
			targets = append(targets, n)
		}
	}
	if !wide && len(targets) == 0 {
		v.field("classroomIds", "En az bir sınıf seçin.")
	}
	if !v.ok() {
		return v.respond(c)
	}

	p, err := activePeriod(s.db)
	if err != nil {
		return err
	}
	rec := Announcement{AuthorID: &u.ID, Title: b.Title, Body: b.Body, IsInstitutionWide: boolInt(wide), PeriodID: &p.ID}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&rec).Error; err != nil {
			return err
		}
		if wide {
			return nil
		}
		for _, id := range targets {
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&AnnouncementClass{AnnouncementID: rec.ID, ClassroomID: id}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": rec.ID})
}
