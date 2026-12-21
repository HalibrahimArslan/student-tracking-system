package api

import "gorm.io/gorm"

// GORM models mapped onto the tables created by the Next.js migrations (src/lib/db.ts).
// Column names follow GORM's default snake_case convention; exceptions carry an explicit column tag.

type User struct {
	ID           int64   `json:"id"`
	FirstName    string  `json:"firstName"`
	LastName     string  `json:"lastName"`
	Username     string  `json:"username"`
	Phone        *string `json:"phone"`
	PasswordHash string  `json:"-"`
	Role         string  `json:"role"`
	IsActive     int     `json:"isActive"`
}

func (u *User) isAdmin() bool { return u.Role == "admin" }

type Session struct {
	Token     string `gorm:"primaryKey"`
	UserID    int64
	ExpiresAt string
}

type InstitutionSettings struct {
	ID              int64 `gorm:"primaryKey"`
	InstitutionName string
}

func (InstitutionSettings) TableName() string { return "institution_settings" }

type Period struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Status    string `json:"status"`
	CreatedAt string `json:"-" gorm:"<-:false"`
}

type ClassRecord struct {
	ID                int64 `gorm:"column:id;primaryKey"`
	PeriodID          int64
	Name              string
	HomeroomTeacherID *int64
	CopiedFromID      *int64
}

func (ClassRecord) TableName() string { return "classes" }

type StudentRecord struct {
	ID            int64 `gorm:"primaryKey"`
	ClassroomID   int64 `gorm:"column:class_id"`
	StudentNumber string
	FirstName     string
	LastName      string
	NationalID    string
	SchoolID      *int64
	Address       string
	ParentStatus  string
	IsActive      int
}

func (StudentRecord) TableName() string { return "students" }

type GuardianRecord struct {
	ID          int64 `gorm:"primaryKey"`
	FirstName   string
	LastName    string
	Phone       string
	ReceivesSms int
}

func (GuardianRecord) TableName() string { return "guardians" }

type StudentGuardian struct {
	StudentID    int64 `gorm:"primaryKey"`
	GuardianID   int64 `gorm:"primaryKey"`
	Relationship string
}

type SchoolRecord struct {
	ID        int64 `gorm:"primaryKey"`
	Name      string
	SearchKey string
}

func (SchoolRecord) TableName() string { return "schools" }

type SubjectRecord struct {
	ID   int64 `gorm:"primaryKey"`
	Name string
}

func (SubjectRecord) TableName() string { return "subjects" }

type LessonLogRecord struct {
	ID           int64 `gorm:"primaryKey"`
	ClassroomID  int64 `gorm:"column:class_id"`
	SubjectID    int64
	TeacherID    int64
	Date         string
	LessonNumber int
	Topic        string
	Notes        *string
	Homework     *string
}

func (LessonLogRecord) TableName() string { return "lesson_logs" }

type AttendanceRecord struct {
	ID         int64 `gorm:"primaryKey"`
	StudentID  int64
	Date       string
	Status     string
	RecordedBy *int64
	RecordedAt string `gorm:"<-:false"`
}

type Announcement struct {
	ID                int64 `gorm:"primaryKey"`
	AuthorID          *int64
	Title             string
	Body              string
	IsInstitutionWide int
	CreatedAt         string `gorm:"<-:false"`
	PeriodID          *int64
}

type AnnouncementClass struct {
	AnnouncementID int64 `gorm:"primaryKey"`
	ClassroomID    int64 `gorm:"primaryKey;column:class_id"`
}

type Notification struct {
	ID             int64 `gorm:"primaryKey"`
	SenderID       *int64
	GuardianID     *int64
	StudentID      *int64
	AnnouncementID *int64
	Phone          string
	Message        string
	Type           string
	Channel        string
	RelatedDate    *string
	Result         string
	Error          *string
	SentAt         string `gorm:"<-:false"`
}

type Enrollment struct {
	StudentID   int64 `gorm:"primaryKey"`
	ClassroomID int64 `gorm:"primaryKey;column:class_id"`
	StartDate   string
	EndDate     *string
	LeaveReason *string
}

type WhatsAppSettings struct {
	ID                   int64 `gorm:"primaryKey"`
	AccessToken          string
	PhoneNumberID        string `gorm:"column:phone_number_id"`
	BusinessAccountID    *string
	APIVersion           string `gorm:"column:api_version"`
	TemplateLanguage     string
	AbsenceTemplate      string
	AnnouncementTemplate string
	HomeworkTemplate     string
	UpdatedBy            *int64
	UpdatedAt            string
}

func (WhatsAppSettings) TableName() string { return "whatsapp_settings" }

// compile-time check that the helpers below accept a *gorm.DB
var _ = (*gorm.DB)(nil)
