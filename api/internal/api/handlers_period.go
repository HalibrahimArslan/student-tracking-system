package api

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Server) listPeriodsHandler(c *fiber.Ctx) error {
	list, err := listPeriods(s.db)
	if err != nil {
		return err
	}
	return c.JSON(list)
}

type periodBody struct {
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

func (b *periodBody) validate(v *validation) {
	b.Name = strings.TrimSpace(b.Name)
	if runeLen(b.Name) < 3 {
		v.field("name", "Dönem adını girin (örn. 2027-2028).")
	} else if runeLen(b.Name) > 60 {
		v.field("name", "En fazla 60 karakter.")
	}
	if !isValidDate(b.StartDate) {
		v.field("startDate", "Başlangıç tarihini seçin.")
	}
	if !isValidDate(b.EndDate) {
		v.field("endDate", "Bitiş tarihini seçin.")
	}
	if isValidDate(b.StartDate) && isValidDate(b.EndDate) && b.EndDate <= b.StartDate {
		v.field("endDate", "Bitiş, başlangıçtan sonra olmalı.")
	}
}

// updatePeriod changes the active period's name and dates.
func (s *Server) updatePeriod(c *fiber.Ctx) error {
	var b periodBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	v := newValidation()
	b.validate(v)
	if !v.ok() {
		return v.respond(c)
	}
	err := s.db.Model(&Period{}).Where("status = 'active'").Updates(map[string]any{"name": b.Name, "start_date": b.StartDate, "end_date": b.EndDate}).Error
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

type rolloverBody struct {
	periodBody
	// CopyClassrooms: classes to carry over, with their new names.
	CopyClassrooms []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"copyClassrooms"`
	LeavingStudentIDs []int64 `json:"leavingStudentIds"`
	Confirmed         bool    `json:"confirmed"`
}

// rollOverToNewPeriod moves to a new period (irreversible):
//  1. the old period is archived and the new one becomes active;
//  2. chosen classes are copied under new names (homeroom teacher kept);
//  3. students move to their class's copy; those marked leaving, or whose class was not copied, become passive.
func (s *Server) rollOverToNewPeriod(c *fiber.Ctx) error {
	var b rolloverBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	active, err := activePeriod(s.db)
	if err != nil {
		return err
	}
	v := newValidation()
	b.validate(v)
	if isValidDate(b.StartDate) && b.StartDate <= active.StartDate {
		v.field("startDate", "Yeni dönem, aktif dönemden sonra başlamalı.")
	}

	var previous []ClassRecord
	if err := s.db.Where("period_id = ?", active.ID).Find(&previous).Error; err != nil {
		return err
	}
	known := map[int64]bool{}
	for _, cl := range previous {
		known[cl.ID] = true
	}
	newNames := map[int64]string{}
	taken := map[string]bool{}
	for _, cp := range b.CopyClassrooms {
		if !known[cp.ID] {
			continue
		}
		field := fmt.Sprintf("name-%d", cp.ID)
		name := upperTR(strings.TrimSpace(cp.Name))
		switch {
		case name == "" || runeLen(name) > 20:
			v.field(field, "Sınıf adını girin (en fazla 20 karakter).")
		case taken[name]:
			v.field(field, "Bu ad başka bir sınıfa verildi.")
		}
		taken[name] = true
		newNames[cp.ID] = name
	}
	if !b.Confirmed {
		v.field("confirmed", "Geçişi onaylayın.")
	}
	if !v.ok() {
		return v.respond(c)
	}

	leaving := map[int64]bool{}
	for _, id := range b.LeavingStudentIDs {
		leaving[id] = true
	}
	var students []StudentRecord
	err = s.db.Joins("JOIN classes s ON s.id = students.class_id").
		Where("s.period_id = ? AND students.is_active = 1", active.ID).Find(&students).Error
	if err != nil {
		return err
	}
	day := today()

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Period{}).Where("id = ?", active.ID).Update("status", "archived").Error; err != nil {
			return err
		}
		next := Period{Name: b.Name, StartDate: b.StartDate, EndDate: b.EndDate, Status: "active"}
		if err := tx.Create(&next).Error; err != nil {
			return err
		}
		classMap := map[int64]int64{}
		for _, old := range previous {
			name, ok := newNames[old.ID]
			if !ok {
				continue
			}
			oldID := old.ID
			rec := ClassRecord{PeriodID: next.ID, Name: name, HomeroomTeacherID: old.HomeroomTeacherID, CopiedFromID: &oldID}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
			classMap[old.ID] = rec.ID
		}
		for _, st := range students {
			newClass, copied := classMap[st.ClassroomID]
			reason := "left"
			if !leaving[st.ID] && copied {
				reason = "transferred"
			}
			if err := tx.Model(&Enrollment{}).Where("student_id = ? AND class_id = ?", st.ID, st.ClassroomID).
				Updates(map[string]any{"end_date": day, "leave_reason": reason}).Error; err != nil {
				return err
			}
			if reason == "transferred" {
				if err := upsertEnrollment(tx, st.ID, newClass, b.StartDate); err != nil {
					return err
				}
				err = tx.Model(&StudentRecord{}).Where("id = ?", st.ID).Update("class_id", newClass).Error
			} else {
				err = tx.Model(&StudentRecord{}).Where("id = ?", st.ID).Update("is_active", 0).Error
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

// upsertEnrollment is INSERT OR REPLACE: an existing row restarts open-ended from startDate.
func upsertEnrollment(tx *gorm.DB, studentID, classroomID int64, startDate string) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "student_id"}, {Name: "class_id"}},
		DoUpdates: clause.Assignments(map[string]any{"start_date": startDate, "end_date": nil, "leave_reason": nil}),
	}).Create(&Enrollment{StudentID: studentID, ClassroomID: classroomID, StartDate: startDate}).Error
}
