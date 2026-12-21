package api

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ---------- institution ----------

func (s *Server) getInstitution(c *fiber.Ctx) error {
	name, _ := s.institutionName()
	return c.JSON(fiber.Map{"institutionName": name})
}

func (s *Server) saveInstitutionName(c *fiber.Ctx) error {
	var b struct {
		InstitutionName string `json:"institutionName"`
	}
	if err := parseBody(c, &b); err != nil {
		return err
	}
	name := strings.TrimSpace(b.InstitutionName)
	if runeLen(name) < 3 {
		v := newValidation()
		v.field("institutionName", "Kurum adını girin.")
		return v.respond(c)
	}
	if err := s.db.Model(&InstitutionSettings{}).Where("id = 1").Update("institution_name", name).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"institutionName": name})
}

// overview: counts for the admin home.
func (s *Server) overview(c *fiber.Ctx) error {
	p, err := activePeriod(s.db)
	if err != nil {
		return err
	}
	var out struct {
		ActiveStudentCount int `json:"activeStudentCount"`
		ClassroomCount     int `json:"classroomCount"`
		TeacherCount       int `json:"teacherCount"`
		SchoolCount        int `json:"schoolCount"`
		SubjectCount       int `json:"subjectCount"`
	}
	err = s.db.Raw(
		`SELECT
		  (SELECT COUNT(*) FROM students o JOIN classes s ON s.id = o.class_id WHERE s.period_id = ? AND o.is_active = 1) AS active_student_count,
		  (SELECT COUNT(*) FROM classes WHERE period_id = ?) AS classroom_count,
		  (SELECT COUNT(*) FROM users WHERE role = 'teacher' AND is_active = 1) AS teacher_count,
		  (SELECT COUNT(*) FROM schools) AS school_count,
		  (SELECT COUNT(*) FROM subjects) AS subject_count`, p.ID, p.ID).Scan(&out).Error
	if err != nil {
		return err
	}
	return c.JSON(out)
}

// ---------- classrooms ----------

type classroomBody struct {
	Name      string `json:"name"`
	TeacherID *int64 `json:"teacherId"`
}

func (s *Server) saveClassroom(c *fiber.Ctx) error {
	var id int64
	if c.Params("id") != "" {
		var err error
		if id, err = idParam(c, "id"); err != nil {
			return err
		}
	}
	var b classroomBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	name := upperTR(strings.TrimSpace(b.Name))
	v := newValidation()
	if name == "" {
		v.field("name", "Sınıf adını girin (örn. 7-A).")
	} else if runeLen(name) > 20 {
		v.field("name", "En fazla 20 karakter.")
	}
	if b.TeacherID != nil && *b.TeacherID <= 0 {
		b.TeacherID = nil
	}
	if !v.ok() {
		return v.respond(c)
	}
	if id != 0 && !isClassroomActive(s.db, id) {
		return formFail(c, "Arşivdeki dönemin sınıfları değiştirilemez.")
	}
	p, err := activePeriod(s.db)
	if err != nil {
		return err
	}
	if exists(s.db, "SELECT id FROM classes WHERE period_id = ? AND name = ? AND id != ?", p.ID, name, id) {
		v.field("name", "Bu dönemde bu adla bir sınıf var.")
		return v.respond(c)
	}
	if id != 0 {
		err = s.db.Model(&ClassRecord{}).Where("id = ?", id).Updates(map[string]any{"name": name, "homeroom_teacher_id": b.TeacherID}).Error
	} else {
		rec := ClassRecord{PeriodID: p.ID, Name: name, HomeroomTeacherID: b.TeacherID}
		err = s.db.Create(&rec).Error
		id = rec.ID
	}
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"id": id})
}

func (s *Server) deleteClassroom(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	if !isClassroomActive(s.db, id) {
		return fail(c, fiber.StatusConflict, "Arşivdeki dönemin sınıfları silinemez.")
	}
	if exists(s.db, "SELECT 1 FROM enrollments WHERE class_id = ?", id) {
		return fail(c, fiber.StatusConflict, "Bu sınıfta öğrenci kaydı var, silinemez.")
	}
	if exists(s.db, "SELECT 1 FROM lesson_logs WHERE class_id = ?", id) {
		return fail(c, fiber.StatusConflict, "Bu sınıfa ait ders kaydı var, silinemez.")
	}
	if err := s.db.Delete(&ClassRecord{}, id).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

// ---------- subjects ----------

var sampleSubjects = []string{"Türkçe", "Matematik", "Fen Bilimleri", "Sosyal Bilgiler", "İngilizce", "Fizik", "Kimya", "Biyoloji", "Tarih", "Coğrafya", "Edebiyat", "Geometri"}

func (s *Server) addSubject(c *fiber.Ctx) error {
	var b struct {
		Name string `json:"name"`
	}
	if err := parseBody(c, &b); err != nil {
		return err
	}
	name := strings.TrimSpace(b.Name)
	v := newValidation()
	if name == "" {
		v.field("name", "Ders adını girin.")
	} else if runeLen(name) > 40 {
		v.field("name", "En fazla 40 karakter.")
	} else if exists(s.db, "SELECT id FROM subjects WHERE lower(name) = lower(?)", name) {
		v.field("name", "Bu ders zaten var.")
	}
	if !v.ok() {
		return v.respond(c)
	}
	rec := SubjectRecord{Name: name}
	if err := s.db.Create(&rec).Error; err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(Subject{ID: rec.ID, Name: rec.Name})
}

func (s *Server) addSampleSubjects(c *fiber.Ctx) error {
	for _, name := range sampleSubjects {
		if err := s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&SubjectRecord{Name: name}).Error; err != nil {
			return err
		}
	}
	return s.listSubjectsHandler(c)
}

func (s *Server) deleteSubject(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	if exists(s.db, "SELECT id FROM lesson_logs WHERE subject_id = ?", id) {
		return fail(c, fiber.StatusConflict, "Bu derse ait ders kaydı var, silinemez.")
	}
	if err := s.db.Delete(&SubjectRecord{}, id).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

// ---------- users ----------

type userBody struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Username  string `json:"username"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
	Password  string `json:"password"`
	IsActive  *bool  `json:"isActive"`
}

func (s *Server) listUsersHandler(c *fiber.Ctx) error {
	list, err := listUsers(s.db)
	if err != nil {
		return err
	}
	return c.JSON(list)
}

func (s *Server) saveUser(c *fiber.Ctx) error {
	var id int64
	if c.Params("id") != "" {
		var err error
		if id, err = idParam(c, "id"); err != nil {
			return err
		}
	}
	self := userOf(c)
	isSelf := id == self.ID
	var b userBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	b.FirstName, b.LastName = strings.TrimSpace(b.FirstName), strings.TrimSpace(b.LastName)
	b.Username = strings.ToLower(strings.TrimSpace(b.Username))
	phone := digitsOnly(b.Phone)

	v := newValidation()
	v.field("firstName", nameError(b.FirstName, "Ad"))
	v.field("lastName", nameError(b.LastName, "Soyad"))
	if !validUsername(b.Username) {
		v.field("username", usernameMsg)
	}
	if phone != "" && !phoneValid(phone) {
		v.field("phone", "Geçerli bir cep telefonu girin.")
	}
	if !isSelf && b.Role != "admin" && b.Role != "teacher" {
		v.field("role", "Rol seçin.")
	}
	if (id == 0 || b.Password != "") && runeLen(b.Password) < 8 {
		v.field("password", "Şifre en az 8 karakter olmalı.")
	}
	if v.ok() && exists(s.db, "SELECT id FROM users WHERE username = ? AND id != ?", b.Username, id) {
		v.field("username", "Bu kullanıcı adı alınmış.")
	}
	if !v.ok() {
		return v.respond(c)
	}

	role, active := b.Role, b.IsActive != nil && *b.IsActive
	if isSelf { // an admin can neither demote nor deactivate their own account
		role, active = "admin", true
	}
	var phonePtr *string
	if phone != "" {
		phonePtr = &phone
	}
	if id != 0 {
		err := s.db.Transaction(func(tx *gorm.DB) error {
			updates := map[string]any{"first_name": b.FirstName, "last_name": b.LastName, "username": b.Username, "phone": phonePtr, "role": role, "is_active": boolInt(active)}
			if b.Password != "" {
				hash, err := hashPassword(b.Password)
				if err != nil {
					return err
				}
				updates["password_hash"] = hash
			}
			if err := tx.Model(&User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
				return err
			}
			// A deactivated user, or one whose password changed, is signed out everywhere.
			if !active || b.Password != "" {
				return tx.Where("user_id = ?", id).Delete(&Session{}).Error
			}
			return nil
		})
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"id": id})
	}
	hash, err := hashPassword(b.Password)
	if err != nil {
		return err
	}
	u := User{FirstName: b.FirstName, LastName: b.LastName, Username: b.Username, Phone: phonePtr, PasswordHash: hash, Role: role, IsActive: boolInt(active)}
	if err := s.db.Create(&u).Error; err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": u.ID})
}

// ---------- schools ----------

func (s *Server) renameSchool(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	var b struct {
		Name string `json:"name"`
	}
	if err := parseBody(c, &b); err != nil {
		return err
	}
	v := newValidation()
	name := strings.TrimSpace(b.Name)
	switch {
	case name == "":
		v.field("name", "Okul adını girin.")
	case runeLen(name) < 3:
		v.field("name", "Okul adı en az 3 harf olmalı.")
	case runeLen(name) > 100:
		v.field("name", "Okul adı en fazla 100 karakter olabilir.")
	}
	if !v.ok() {
		return v.respond(c)
	}
	if !exists(s.db, "SELECT id FROM schools WHERE id = ?", id) {
		return fail(c, fiber.StatusNotFound, "Okul bulunamadı.")
	}
	name = capitalizeWords(name)
	key := searchKey(name)
	// The school's own key is not a clash, so "atatürk ortaokulu" → "Atatürk Ortaokulu" is allowed.
	var clash SchoolRecord
	if err := s.db.Where("search_key = ? AND id != ?", key, id).Take(&clash).Error; err == nil {
		v.field("name", "Bu ad “"+clash.Name+"” ile aynı. Birleştirmeyi kullanın.")
		return v.respond(c)
	}
	if err := s.db.Model(&SchoolRecord{}).Where("id = ?", id).Updates(map[string]any{"name": name, "search_key": key}).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"id": id, "name": name})
}

// mergeSchool moves every student (active or not) of school :id to targetId, then deletes :id.
func (s *Server) mergeSchool(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	var b struct {
		TargetID int64 `json:"targetId"`
	}
	if err := parseBody(c, &b); err != nil {
		return err
	}
	if !exists(s.db, "SELECT id FROM schools WHERE id = ?", id) {
		return fail(c, fiber.StatusNotFound, "Okul bulunamadı.")
	}
	if b.TargetID <= 0 || b.TargetID == id || !exists(s.db, "SELECT id FROM schools WHERE id = ?", b.TargetID) {
		v := newValidation()
		v.field("targetId", "Birleştirilecek başka bir okul seçin.")
		return v.respond(c)
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&StudentRecord{}).Where("school_id = ?", id).Update("school_id", b.TargetID).Error; err != nil {
			return err
		}
		return tx.Delete(&SchoolRecord{}, id).Error
	})
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"id": b.TargetID})
}

// deleteSchool deletes a school only when no student, active or passive, points to it.
func (s *Server) deleteSchool(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	if exists(s.db, "SELECT id FROM students WHERE school_id = ?", id) {
		return fail(c, fiber.StatusConflict, "Bu okulda öğrenci kaydı var, silinemez.")
	}
	if err := s.db.Delete(&SchoolRecord{}, id).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}
