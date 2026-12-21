package api

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// listStudentStatusesHandler: ?periodId= (default active), ?classroomId=, ?status=active|inactive|all (default active).
func (s *Server) listStudentStatusesHandler(c *fiber.Ctx) error {
	periodID := int64(c.QueryInt("periodId", 0))
	if periodID == 0 {
		p, err := activePeriod(s.db)
		if err != nil {
			return err
		}
		periodID = p.ID
	}
	status := c.Query("status", "active")
	if status != "active" && status != "inactive" && status != "all" {
		return fiber.NewError(fiber.StatusBadRequest, "Geçersiz durum.")
	}
	var period Period
	if err := s.db.First(&period, periodID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Dönem bulunamadı.")
	}
	rows, err := listStudentStatuses(s.db, periodID, int64(c.QueryInt("classroomId", 0)), status)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"period": period, "students": rows})
}

type studentBody struct {
	StudentNumber string `json:"studentNumber"`
	FirstName     string `json:"firstName"`
	LastName      string `json:"lastName"`
	NationalID    string `json:"nationalId"`
	// The school combobox sends either an existing school's id or, for a school not in the list, its typed name.
	SchoolID     *int64 `json:"schoolId"`
	NewSchool    string `json:"newSchool"`
	ClassroomID  int64  `json:"classroomId"`
	Address      string `json:"address"`
	ParentStatus string `json:"parentStatus"`
}

var parentStatuses = map[string]bool{"together": true, "separated": true, "mother_deceased": true, "father_deceased": true, "both_deceased": true}
var relationships = map[string]bool{"mother": true, "father": true, "legal_guardian": true, "other": true}

func (s *Server) saveStudent(c *fiber.Ctx) error {
	var id int64
	if c.Params("id") != "" {
		var err error
		if id, err = idParam(c, "id"); err != nil {
			return err
		}
	}
	var b studentBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	b.StudentNumber = digitsOnly(b.StudentNumber)
	b.FirstName, b.LastName = strings.TrimSpace(b.FirstName), strings.TrimSpace(b.LastName)
	b.NationalID = digitsOnly(b.NationalID)
	b.Address = strings.TrimSpace(b.Address)
	b.NewSchool = strings.TrimSpace(b.NewSchool)
	if b.SchoolID != nil && *b.SchoolID <= 0 {
		b.SchoolID = nil
	}

	v := newValidation()
	if n := len(b.StudentNumber); n < 1 || n > 6 {
		v.field("studentNumber", "Öğrenci numarasını girin.")
	}
	v.field("firstName", nameError(b.FirstName, "Ad"))
	v.field("lastName", nameError(b.LastName, "Soyad"))
	v.field("nationalId", nationalIDError(b.NationalID))
	if runeLen(b.NewSchool) > 100 {
		v.field("schoolId", "Okul adı en fazla 100 karakter olabilir.")
	} else if b.SchoolID == nil && b.NewSchool == "" {
		v.field("schoolId", "Öğrencinin gittiği okulu seçin ya da yazın.")
	} else if b.SchoolID == nil && runeLen(b.NewSchool) < 3 {
		v.field("schoolId", "Okul adı en az 3 harf olmalı.")
	}
	if b.ClassroomID <= 0 {
		v.field("classroomId", "Sınıf seçin.")
	}
	if runeLen(b.Address) < 10 {
		v.field("address", "Adres en az 10 karakter olmalı.")
	} else if runeLen(b.Address) > 300 {
		v.field("address", "Adres en fazla 300 karakter olabilir.")
	}
	if !parentStatuses[b.ParentStatus] {
		v.field("parentStatus", "Anne-baba durumunu seçin.")
	}
	if !v.ok() {
		return v.respond(c)
	}
	if exists(s.db, "SELECT id FROM students WHERE national_id = ? AND id != ?", b.NationalID, id) {
		v.field("nationalId", "Bu TC ile kayıtlı bir öğrenci var.")
	}
	if !isClassroomActive(s.db, b.ClassroomID) {
		v.field("classroomId", "Sınıf seçin.")
	}
	if b.SchoolID != nil && !exists(s.db, "SELECT id FROM schools WHERE id = ?", *b.SchoolID) {
		v.field("schoolId", "Okulu listeden seçin.")
	}
	if !v.ok() {
		return v.respond(c)
	}

	var saved int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		schoolID := b.SchoolID
		if schoolID == nil {
			// A typed school that already exists (same search key) is reused instead of duplicated.
			name := capitalizeWords(b.NewSchool)
			key := searchKey(name)
			var sc SchoolRecord
			err := tx.Where("search_key = ?", key).Take(&sc).Error
			if isNotFound(err) {
				sc = SchoolRecord{Name: name, SearchKey: key}
				err = tx.Create(&sc).Error
			}
			if err != nil {
				return err
			}
			schoolID = &sc.ID
		}
		rec := StudentRecord{ClassroomID: b.ClassroomID, StudentNumber: b.StudentNumber, FirstName: b.FirstName, LastName: b.LastName,
			NationalID: b.NationalID, SchoolID: schoolID, Address: b.Address, ParentStatus: b.ParentStatus, IsActive: 1}
		if id == 0 {
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
			saved = rec.ID
			return tx.Create(&Enrollment{StudentID: rec.ID, ClassroomID: b.ClassroomID, StartDate: today()}).Error
		}
		var current StudentRecord
		if err := tx.First(&current, id).Error; err != nil {
			return err
		}
		saved = id
		err := tx.Model(&StudentRecord{}).Where("id = ?", id).Updates(map[string]any{
			"class_id": rec.ClassroomID, "student_number": rec.StudentNumber, "first_name": rec.FirstName, "last_name": rec.LastName,
			"national_id": rec.NationalID, "school_id": rec.SchoolID, "address": rec.Address, "parent_status": rec.ParentStatus,
		}).Error
		if err != nil {
			return err
		}
		// A class change updates the enrollment history.
		if current.ClassroomID != b.ClassroomID {
			if err := tx.Model(&Enrollment{}).Where("student_id = ? AND class_id = ?", id, current.ClassroomID).
				Updates(map[string]any{"end_date": today(), "leave_reason": "class_changed"}).Error; err != nil {
				return err
			}
			return upsertEnrollment(tx, id, b.ClassroomID, today())
		}
		return nil
	})
	if isNotFound(err) {
		return fail(c, fiber.StatusNotFound, "Öğrenci bulunamadı.")
	}
	if err != nil {
		return err
	}
	status := fiber.StatusOK
	if id == 0 {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(fiber.Map{"id": saved})
}

func (s *Server) setStudentActive(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	res := s.db.Model(&StudentRecord{}).Where("id = ?", id).Update("is_active", gorm.Expr("1 - is_active"))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fail(c, fiber.StatusNotFound, "Öğrenci bulunamadı.")
	}
	var st StudentRecord
	if err := s.db.Select("is_active").First(&st, id).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"isActive": st.IsActive == 1})
}

// ---------- guardians ----------

type guardianBody struct {
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	Phone        string `json:"phone"`
	Relationship string `json:"relationship"`
	Sms          bool   `json:"sms"`
	// LinkGuardian confirms linking an already-registered guardian with the same phone (siblings).
	LinkGuardian bool `json:"linkGuardian"`
}

func (s *Server) saveGuardian(c *fiber.Ctx) error {
	studentID, err := idParam(c, "id")
	if err != nil {
		return err
	}
	var guardianID int64
	if c.Params("guardianId") != "" {
		if guardianID, err = idParam(c, "guardianId"); err != nil {
			return err
		}
	}
	var b guardianBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	b.FirstName, b.LastName = strings.TrimSpace(b.FirstName), strings.TrimSpace(b.LastName)
	b.Phone = digitsOnly(b.Phone)
	v := newValidation()
	v.field("firstName", nameError(b.FirstName, "Ad"))
	v.field("lastName", nameError(b.LastName, "Soyad"))
	if !phoneValid(b.Phone) {
		v.field("phone", "Geçerli bir cep telefonu girin.")
	}
	if !relationships[b.Relationship] {
		v.field("relationship", "Yakınlık seçin.")
	}
	if !v.ok() {
		return v.respond(c)
	}
	if !exists(s.db, "SELECT id FROM students WHERE id = ?", studentID) {
		return fail(c, fiber.StatusNotFound, "Öğrenci bulunamadı.")
	}

	var other GuardianRecord
	err = s.db.Where("phone = ?", b.Phone).Take(&other).Error
	if err != nil && !isNotFound(err) {
		return err
	}
	if err == nil && other.ID != guardianID {
		// The number belongs to another guardian: with confirmation that guardian is linked to the student.
		if !b.LinkGuardian {
			return formFail(c, "Bu numara "+other.FirstName+" "+other.LastName+" adına kayıtlı. Kaydet'e tekrar basarsanız bu veli öğrenciye bağlanır.")
		}
		err = s.db.Transaction(func(tx *gorm.DB) error {
			if guardianID != 0 {
				if err := tx.Where("student_id = ? AND guardian_id = ?", studentID, guardianID).Delete(&StudentGuardian{}).Error; err != nil {
					return err
				}
			}
			return tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "student_id"}, {Name: "guardian_id"}},
				DoUpdates: clause.AssignmentColumns([]string{"relationship"}),
			}).Create(&StudentGuardian{StudentID: studentID, GuardianID: other.ID, Relationship: b.Relationship}).Error
		})
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"guardianId": other.ID})
	}

	saved := guardianID
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if guardianID != 0 {
			err := tx.Model(&GuardianRecord{}).Where("id = ?", guardianID).Updates(map[string]any{
				"first_name": b.FirstName, "last_name": b.LastName, "phone": b.Phone, "receives_sms": boolInt(b.Sms)}).Error
			if err != nil {
				return err
			}
			return tx.Model(&StudentGuardian{}).Where("student_id = ? AND guardian_id = ?", studentID, guardianID).Update("relationship", b.Relationship).Error
		}
		g := GuardianRecord{FirstName: b.FirstName, LastName: b.LastName, Phone: b.Phone, ReceivesSms: boolInt(b.Sms)}
		if err := tx.Create(&g).Error; err != nil {
			return err
		}
		saved = g.ID
		return tx.Create(&StudentGuardian{StudentID: studentID, GuardianID: g.ID, Relationship: b.Relationship}).Error
	})
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"guardianId": saved})
}

func (s *Server) removeGuardian(c *fiber.Ctx) error {
	studentID, err := idParam(c, "id")
	if err != nil {
		return err
	}
	guardianID, err := idParam(c, "guardianId")
	if err != nil {
		return err
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("student_id = ? AND guardian_id = ?", studentID, guardianID).Delete(&StudentGuardian{}).Error; err != nil {
			return err
		}
		// The guardian record goes too unless another student still uses it.
		return tx.Where("id = ? AND NOT EXISTS (SELECT 1 FROM student_guardians WHERE guardian_id = ?)", guardianID, guardianID).Delete(&GuardianRecord{}).Error
	})
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}
