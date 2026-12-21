package api

import (
	"errors"

	"gorm.io/gorm"
)

// Read queries. Joins and aggregates use Raw(...).Scan into view structs (columns map to snake_case field names);
// plain lookups use the models in models.go.

// ---------- periods ----------

// activePeriod: the schema migration always creates one active period.
func activePeriod(db *gorm.DB) (*Period, error) {
	var p Period
	if err := db.Where("status = 'active'").First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

type PeriodSummary struct {
	Period
	ClassroomCount int `json:"classroomCount"`
	StudentCount   int `json:"studentCount"`
}

func listPeriods(db *gorm.DB) ([]PeriodSummary, error) {
	out := []PeriodSummary{}
	err := db.Raw(`
		SELECT d.id, d.name, d.start_date, d.end_date, d.status,
		  (SELECT COUNT(*) FROM classes s WHERE s.period_id = d.id) AS classroom_count,
		  (SELECT COUNT(DISTINCT sk.student_id) FROM enrollments sk JOIN classes s ON s.id = sk.class_id WHERE s.period_id = d.id) AS student_count
		FROM periods d ORDER BY d.start_date DESC, d.id DESC`).Scan(&out).Error
	return out, err
}

// isClassroomActive: classes of archived periods are read-only.
func isClassroomActive(db *gorm.DB, classroomID int64) bool {
	return exists(db, "SELECT s.id FROM classes s JOIN periods d ON d.id = s.period_id WHERE s.id = ? AND d.status = 'active'", classroomID)
}

// ---------- classrooms ----------

type Classroom struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	HomeroomTeacherID *int64  `json:"homeroomTeacherId"`
	TeacherName       *string `json:"teacherName"`
	StudentCount      int     `json:"studentCount"`
}

func listClassrooms(db *gorm.DB, periodID int64) ([]Classroom, error) {
	out := []Classroom{}
	err := db.Raw(
		`SELECT s.id, s.name, s.homeroom_teacher_id, k.first_name || ' ' || k.last_name AS teacher_name,
		   (SELECT COUNT(*) FROM students o WHERE o.class_id = s.id AND o.is_active = 1) AS student_count
		 FROM classes s LEFT JOIN users k ON k.id = s.homeroom_teacher_id
		 WHERE s.period_id = ? ORDER BY s.name`, periodID).Scan(&out).Error
	return out, err
}

// listAuthorizedClassrooms: admins see every class of the active period; teachers only their own homeroom classes.
func listAuthorizedClassrooms(db *gorm.DB, u *User) ([]Classroom, error) {
	p, err := activePeriod(db)
	if err != nil {
		return nil, err
	}
	all, err := listClassrooms(db, p.ID)
	if err != nil || u.isAdmin() {
		return all, err
	}
	own := []Classroom{}
	for _, c := range all {
		if c.HomeroomTeacherID != nil && *c.HomeroomTeacherID == u.ID {
			own = append(own, c)
		}
	}
	return own, nil
}

func canAccessClassroom(db *gorm.DB, u *User, classroomID int64) (bool, error) {
	list, err := listAuthorizedClassrooms(db, u)
	if err != nil {
		return false, err
	}
	for _, c := range list {
		if c.ID == classroomID {
			return true, nil
		}
	}
	return false, nil
}

// ---------- students & guardians ----------

// studentRow is one students row joined with its class and school names.
type studentRow struct {
	ID            int64
	ClassroomID   int64
	ClassroomName string
	StudentNumber string
	FirstName     string
	LastName      string
	SchoolID      *int64
	SchoolName    *string
	IsActive      int
	NationalID    string
	Address       string
	ParentStatus  string
}

type Student struct {
	ID            int64   `json:"id"`
	ClassroomID   int64   `json:"classroomId"`
	ClassroomName string  `json:"classroomName"`
	StudentNumber string  `json:"studentNumber"`
	FirstName     string  `json:"firstName"`
	LastName      string  `json:"lastName"`
	SchoolID      *int64  `json:"schoolId"`
	SchoolName    *string `json:"schoolName"`
	IsActive      int     `json:"isActive"`
	// KVKK: national id, address and parent status are sent to admins only; teachers never receive them.
	NationalID       *string `json:"nationalId,omitempty"`
	NationalIDMasked *string `json:"nationalIdMasked,omitempty"`
	Address          *string `json:"address,omitempty"`
	AddressMasked    *string `json:"addressMasked,omitempty"`
	ParentStatus     *string `json:"parentStatus,omitempty"`
}

func (r studentRow) view(admin bool) Student {
	st := Student{ID: r.ID, ClassroomID: r.ClassroomID, ClassroomName: r.ClassroomName, StudentNumber: r.StudentNumber, FirstName: r.FirstName,
		LastName: r.LastName, SchoolID: r.SchoolID, SchoolName: r.SchoolName, IsActive: r.IsActive}
	if admin {
		masked, maskedAddr := maskNationalID(r.NationalID), maskAddress(r.Address)
		nationalID, address, status := r.NationalID, r.Address, r.ParentStatus
		st.NationalID, st.NationalIDMasked = &nationalID, &masked
		st.Address, st.AddressMasked = &address, &maskedAddr
		st.ParentStatus = &status
	}
	return st
}

const studentSelect = `SELECT o.id, o.class_id AS classroom_id, s.name AS classroom_name, o.student_number, o.first_name, o.last_name,
	o.school_id, sc.name AS school_name, o.is_active, o.national_id, o.address, o.parent_status
	FROM students o JOIN classes s ON s.id = o.class_id LEFT JOIN schools sc ON sc.id = o.school_id`

func getStudent(db *gorm.DB, id int64, admin bool) (*Student, error) {
	var rows []studentRow
	if err := db.Raw(studentSelect+" WHERE o.id = ?", id).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	st := rows[0].view(admin)
	return &st, nil
}

func listClassroomStudents(db *gorm.DB, classroomID int64, admin bool) ([]Student, error) {
	var rows []studentRow
	if err := db.Raw(studentSelect+" WHERE o.class_id = ? AND o.is_active = 1 ORDER BY CAST(o.student_number AS INTEGER), o.first_name, o.last_name", classroomID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Student, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.view(admin))
	}
	return out, nil
}

type Guardian struct {
	ID           int64  `json:"id"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	Phone        string `json:"phone"`
	ReceivesSms  int    `json:"receivesSms"`
	Relationship string `json:"relationship"`
}

func listStudentGuardians(db *gorm.DB, studentID int64) ([]Guardian, error) {
	out := []Guardian{}
	err := db.Raw(`SELECT v.id, v.first_name, v.last_name, v.phone, v.receives_sms, ov.relationship
		FROM guardians v JOIN student_guardians ov ON ov.guardian_id = v.id WHERE ov.student_id = ? ORDER BY ov.relationship`, studentID).Scan(&out).Error
	return out, err
}

// ---------- attendance ----------

var attendanceStatuses = map[string]bool{"present": true, "absent": true, "late": true, "excused": true}

type AttendanceEntry struct {
	StudentID  int64  `json:"studentId"`
	Status     string `json:"status"`
	RecordedAt string `json:"recordedAt"`
}

func getAttendance(db *gorm.DB, classroomID int64, date string) ([]AttendanceEntry, error) {
	out := []AttendanceEntry{}
	err := db.Raw(`SELECT y.student_id, y.status, y.recorded_at FROM attendance_records y JOIN students o ON o.id = y.student_id
		WHERE o.class_id = ? AND y.date = ?`, classroomID, date).Scan(&out).Error
	return out, err
}

type ClassroomSummary struct {
	Classroom                Classroom `json:"classroom"`
	IsRecorded               bool      `json:"isRecorded"`
	AbsenceCount             int       `json:"absenceCount"`
	PendingNotificationCount int       `json:"pendingNotificationCount"`
}

func dailySummary(db *gorm.DB, date string, classrooms []Classroom) ([]ClassroomSummary, error) {
	var rows []struct {
		ClassroomID              int64
		AttendanceCount          int
		AbsenceCount             int
		PendingNotificationCount int
	}
	err := db.Raw(
		`SELECT o.class_id AS classroom_id, COUNT(y.id) AS attendance_count,
		   COALESCE(SUM(CASE WHEN y.status = 'absent' THEN 1 ELSE 0 END), 0) AS absence_count,
		   COALESCE(SUM(CASE WHEN y.status = 'absent' AND NOT EXISTS (
		     SELECT 1 FROM notifications b WHERE b.student_id = o.id AND b.type = 'absence' AND b.related_date = y.date AND b.result != 'failed'
		   ) THEN 1 ELSE 0 END), 0) AS pending_notification_count
		 FROM students o LEFT JOIN attendance_records y ON y.student_id = o.id AND y.date = ?
		 WHERE o.is_active = 1 GROUP BY o.class_id`, date).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	byClass := map[int64]int{}
	for i, r := range rows {
		byClass[r.ClassroomID] = i
	}
	out := make([]ClassroomSummary, 0, len(classrooms))
	for _, c := range classrooms {
		s := ClassroomSummary{Classroom: c}
		if i, ok := byClass[c.ID]; ok {
			r := rows[i]
			s.IsRecorded, s.AbsenceCount, s.PendingNotificationCount = r.AttendanceCount > 0, r.AbsenceCount, r.PendingNotificationCount
		}
		out = append(out, s)
	}
	return out, nil
}

type AbsentStudent struct {
	ID                int64  `json:"id"`
	FirstName         string `json:"firstName"`
	LastName          string `json:"lastName"`
	ClassroomName     string `json:"classroomName"`
	ClassroomID       int64  `json:"classroomId"`
	NotificationCount int    `json:"notificationCount"`
}

func listAbsentStudents(db *gorm.DB, date string, classroomIDs []int64) ([]AbsentStudent, error) {
	out := []AbsentStudent{}
	if len(classroomIDs) == 0 {
		return out, nil
	}
	err := db.Raw(
		`SELECT o.id, o.first_name, o.last_name, s.name AS classroom_name, s.id AS classroom_id,
		   (SELECT COUNT(*) FROM notifications b WHERE b.student_id = o.id AND b.type = 'absence' AND b.related_date = y.date AND b.result != 'failed') AS notification_count
		 FROM attendance_records y JOIN students o ON o.id = y.student_id JOIN classes s ON s.id = o.class_id
		 WHERE y.date = ? AND y.status = 'absent' AND o.class_id IN ? ORDER BY s.name, o.first_name`, date, classroomIDs).Scan(&out).Error
	return out, err
}

func getAbsenceCounts(db *gorm.DB, studentID int64) (map[string]int, error) {
	counts := map[string]int{"present": 0, "absent": 0, "late": 0, "excused": 0}
	var rows []struct {
		Status string
		Count  int
	}
	if err := db.Raw("SELECT status, COUNT(*) AS count FROM attendance_records WHERE student_id = ? GROUP BY status", studentID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

// ---------- schools, subjects, users ----------

type School struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	StudentCount int    `json:"studentCount"`
}

// listSchools counts every student (active or not) so a school with only passive students never looks unused.
func listSchools(db *gorm.DB) ([]School, error) {
	out := []School{}
	err := db.Raw(`SELECT sc.id, sc.name, (SELECT COUNT(*) FROM students o WHERE o.school_id = sc.id) AS student_count FROM schools sc ORDER BY sc.name COLLATE NOCASE`).Scan(&out).Error
	return out, err
}

type Subject struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func listSubjects(db *gorm.DB) ([]Subject, error) {
	out := []Subject{}
	err := db.Model(&SubjectRecord{}).Order("name").Find(&out).Error
	return out, err
}

func listUsers(db *gorm.DB) ([]User, error) {
	out := []User{}
	err := db.Order("is_active DESC, first_name, last_name").Find(&out).Error
	return out, err
}

// ---------- lesson logs ----------

type LessonLog struct {
	ID            int64   `json:"id"`
	ClassroomID   int64   `json:"classroomId"`
	SubjectID     int64   `json:"subjectId"`
	TeacherID     int64   `json:"teacherId"`
	Date          string  `json:"date"`
	LessonNumber  int     `json:"lessonNumber"`
	Topic         string  `json:"topic"`
	Notes         *string `json:"notes"`
	Homework      *string `json:"homework"`
	ClassroomName string  `json:"classroomName"`
	SubjectName   string  `json:"subjectName"`
	TeacherName   string  `json:"teacherName"`
}

func listLessonLogs(db *gorm.DB, teacherID int64) ([]LessonLog, error) {
	p, err := activePeriod(db)
	if err != nil {
		return nil, err
	}
	q := db.Table("lesson_logs dk").
		Select(`dk.id, dk.class_id AS classroom_id, dk.subject_id, dk.teacher_id, dk.date, dk.lesson_number, dk.topic, dk.notes, dk.homework,
			s.name AS classroom_name, d.name AS subject_name, k.first_name || ' ' || k.last_name AS teacher_name`).
		Joins("JOIN classes s ON s.id = dk.class_id").
		Joins("JOIN subjects d ON d.id = dk.subject_id").
		Joins("JOIN users k ON k.id = dk.teacher_id").
		Where("s.period_id = ?", p.ID)
	if teacherID != 0 {
		q = q.Where("dk.teacher_id = ?", teacherID)
	}
	out := []LessonLog{}
	err = q.Order("dk.date DESC, dk.lesson_number DESC").Limit(200).Scan(&out).Error
	return out, err
}

// ---------- recipients ----------

type Recipient struct {
	GuardianID int64  `json:"guardianId"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
}

// listClassroomGuardians: guardians who receive notifications for the given classes (or the whole active period), unique by phone.
func listClassroomGuardians(db *gorm.DB, classroomIDs []int64, all bool) ([]Recipient, error) {
	out := []Recipient{}
	q := db.Table("guardians v").
		Select("MIN(v.id) AS guardian_id, MIN(v.first_name || ' ' || v.last_name) AS name, v.phone").
		Joins("JOIN student_guardians ov ON ov.guardian_id = v.id").
		Joins("JOIN students o ON o.id = ov.student_id").
		Where("o.is_active = 1 AND v.receives_sms = 1")
	if all {
		p, err := activePeriod(db)
		if err != nil {
			return nil, err
		}
		q = q.Where("o.class_id IN (SELECT id FROM classes WHERE period_id = ?)", p.ID)
	} else {
		if len(classroomIDs) == 0 {
			return out, nil
		}
		q = q.Where("o.class_id IN ?", classroomIDs)
	}
	err := q.Group("v.phone").Order("name").Scan(&out).Error
	return out, err
}

// ---------- student status panel ----------

type StudentStatusRow struct {
	ID            int64   `json:"id"`
	StudentNumber string  `json:"studentNumber"`
	FirstName     string  `json:"firstName"`
	LastName      string  `json:"lastName"`
	IsActive      int     `json:"isActive"`
	ClassroomID   int64   `json:"classroomId"`
	ClassroomName string  `json:"classroomName"`
	PresentCount  int     `json:"presentCount"`
	AbsentCount   int     `json:"absentCount"`
	LateCount     int     `json:"lateCount"`
	ExcusedCount  int     `json:"excusedCount"`
	LastAbsence   *string `json:"lastAbsence"`
	WasNotified   *bool   `json:"wasNotified"`
	GuardianCount int     `json:"guardianCount"`
}

// listStudentStatuses: attendance counts of a period's students in one query (no N+1). See the long comment on
// listStudentStatuses in src/lib/queries.ts for how enrollments and the period's date range are applied.
// The window-function CTE has no sensible ORM form, so it stays raw SQL.
func listStudentStatuses(db *gorm.DB, periodID, classroomID int64, status string) ([]StudentStatusRow, error) {
	out := []StudentStatusRow{}
	err := db.Raw(
		`WITH d AS (SELECT id, start_date, end_date FROM periods WHERE id = ?),
		 enrollment_rows AS (
		   SELECT sk.student_id, sk.class_id, s.name AS classroom_name,
		     MAX(COALESCE(sk.end_date, '9999-12-31')) OVER (PARTITION BY sk.student_id) AS enrollment_end,
		     ROW_NUMBER() OVER (PARTITION BY sk.student_id ORDER BY sk.end_date IS NOT NULL, sk.start_date DESC, sk.class_id DESC) AS row_number
		   FROM enrollments sk JOIN classes s ON s.id = sk.class_id JOIN d ON d.id = s.period_id
		 ),
		 student_period_enrollments AS (
		   SELECT k.student_id, k.class_id, k.classroom_name, d.start_date AS first_date, MIN(d.end_date, k.enrollment_end) AS last_date
		   FROM enrollment_rows k CROSS JOIN d WHERE k.row_number = 1
		 ),
		 attendance_counts AS (
		   SELECT y.student_id,
		     SUM(y.status = 'present') AS present_count, SUM(y.status = 'absent') AS absent_count, SUM(y.status = 'late') AS late_count, SUM(y.status = 'excused') AS excused_count,
		     MAX(CASE WHEN y.status = 'absent' THEN y.date END) AS last_absence
		   FROM attendance_records y JOIN student_period_enrollments ON student_period_enrollments.student_id = y.student_id AND y.date BETWEEN student_period_enrollments.first_date AND student_period_enrollments.last_date
		   GROUP BY y.student_id
		 )
		 SELECT o.id, o.student_number, o.first_name, o.last_name, o.is_active, student_period_enrollments.class_id AS classroom_id, student_period_enrollments.classroom_name,
		   COALESCE(attendance_counts.present_count, 0) AS present_count, COALESCE(attendance_counts.absent_count, 0) AS absent_count,
		   COALESCE(attendance_counts.late_count, 0) AS late_count, COALESCE(attendance_counts.excused_count, 0) AS excused_count,
		   attendance_counts.last_absence,
		   CASE WHEN attendance_counts.last_absence IS NULL THEN NULL ELSE EXISTS (
		     SELECT 1 FROM notifications b WHERE b.student_id = o.id AND b.type = 'absence'
		       AND b.related_date = attendance_counts.last_absence AND b.result != 'failed'
		   ) END AS was_notified,
		   (SELECT COUNT(*) FROM student_guardians ov WHERE ov.student_id = o.id) AS guardian_count
		 FROM student_period_enrollments JOIN students o ON o.id = student_period_enrollments.student_id LEFT JOIN attendance_counts ON attendance_counts.student_id = o.id
		 WHERE (? = 0 OR student_period_enrollments.class_id = ?) AND (? = 'all' OR o.is_active = (? = 'active'))
		 ORDER BY o.first_name, o.last_name`,
		periodID, classroomID, classroomID, status, status).Scan(&out).Error
	return out, err
}

func isNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
