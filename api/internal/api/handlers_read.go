package api

import (
	"github.com/gofiber/fiber/v2"
)

// Read-only endpoints available to every signed-in user (teachers are limited to their own classes).

func (s *Server) getActivePeriodHandler(c *fiber.Ctx) error {
	p, err := activePeriod(s.db)
	if err != nil {
		return err
	}
	return c.JSON(p)
}

func (s *Server) listClassroomsHandler(c *fiber.Ctx) error {
	list, err := listAuthorizedClassrooms(s.db, userOf(c))
	if err != nil {
		return err
	}
	return c.JSON(list)
}

func (s *Server) listSubjectsHandler(c *fiber.Ctx) error {
	list, err := listSubjects(s.db)
	if err != nil {
		return err
	}
	return c.JSON(list)
}

func (s *Server) listSchoolsHandler(c *fiber.Ctx) error {
	list, err := listSchools(s.db)
	if err != nil {
		return err
	}
	return c.JSON(list)
}

// dateQuery reads ?date= (default today) and rejects malformed values.
func dateQuery(c *fiber.Ctx) (string, error) {
	date := c.Query("date", today())
	if !isValidDate(date) {
		return "", fiber.NewError(fiber.StatusBadRequest, "Geçersiz tarih.")
	}
	return date, nil
}

// dashboard: today's attendance status of the user's classes and how many still need attendance.
func (s *Server) dashboard(c *fiber.Ctx) error {
	date, err := dateQuery(c)
	if err != nil {
		return err
	}
	u := userOf(c)
	classrooms, err := listAuthorizedClassrooms(s.db, u)
	if err != nil {
		return err
	}
	summary, err := dailySummary(s.db, date, classrooms)
	if err != nil {
		return err
	}
	pending := 0
	for _, row := range summary {
		if !row.IsRecorded && row.Classroom.StudentCount > 0 {
			pending++
		}
	}
	return c.JSON(fiber.Map{"date": date, "classrooms": summary, "pendingAttendanceCount": pending})
}

// authorizedClassroom loads :id and answers 403 unless the user may see that class.
func (s *Server) authorizedClassroom(c *fiber.Ctx) (int64, error) {
	id, err := idParam(c, "id")
	if err != nil {
		return 0, err
	}
	ok, err := canAccessClassroom(s.db, userOf(c), id)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fiber.NewError(fiber.StatusForbidden, "Bu sınıf için yetkiniz yok.")
	}
	return id, nil
}

func (s *Server) listClassroomStudentsHandler(c *fiber.Ctx) error {
	id, err := s.authorizedClassroom(c)
	if err != nil {
		return err
	}
	list, err := listClassroomStudents(s.db, id, userOf(c).isAdmin())
	if err != nil {
		return err
	}
	return c.JSON(list)
}

func (s *Server) getAttendanceHandler(c *fiber.Ctx) error {
	id, err := s.authorizedClassroom(c)
	if err != nil {
		return err
	}
	date, err := dateQuery(c)
	if err != nil {
		return err
	}
	list, err := getAttendance(s.db, id, date)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"date": date, "records": list})
}

func (s *Server) listAbsentHandler(c *fiber.Ctx) error {
	date, err := dateQuery(c)
	if err != nil {
		return err
	}
	classrooms, err := listAuthorizedClassrooms(s.db, userOf(c))
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(classrooms))
	for _, cl := range classrooms {
		ids = append(ids, cl.ID)
	}
	list, err := listAbsentStudents(s.db, date, ids)
	if err != nil {
		return err
	}
	return c.JSON(list)
}

func (s *Server) getStudentHandler(c *fiber.Ctx) error {
	id, err := idParam(c, "id")
	if err != nil {
		return err
	}
	u := userOf(c)
	st, err := getStudent(s.db, id, u.isAdmin())
	if err != nil {
		return err
	}
	if st == nil {
		return fail(c, fiber.StatusNotFound, "Öğrenci bulunamadı.")
	}
	ok, err := canAccessClassroom(s.db, u, st.ClassroomID)
	if err != nil {
		return err
	}
	if !ok {
		return fail(c, fiber.StatusForbidden, "Bu öğrenci için yetkiniz yok.")
	}
	guardians, err := listStudentGuardians(s.db, id)
	if err != nil {
		return err
	}
	counts, err := getAbsenceCounts(s.db, id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"student": st, "guardians": guardians, "attendanceCounts": counts})
}

func (s *Server) listLessonLogsHandler(c *fiber.Ctx) error {
	u := userOf(c)
	var teacherID int64
	if !u.isAdmin() {
		teacherID = u.ID
	}
	list, err := listLessonLogs(s.db, teacherID)
	if err != nil {
		return err
	}
	return c.JSON(list)
}
