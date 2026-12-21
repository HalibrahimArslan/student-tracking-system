package api

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const whatsAppNotConfigured = "WhatsApp ayarlı değil. Yönetici Kurum → WhatsApp ayarları ekranından kurabilir; bu sırada SMS ile gönderebilirsiniz (sayfayı yenileyin)."

// ---------- WhatsApp settings (admin) ----------

var (
	templateNamePat = regexp.MustCompile(`^[a-z0-9_]{1,512}$`)
	idPat           = regexp.MustCompile(`^\d{5,25}$`)
	tokenPat        = regexp.MustCompile(`^\S{20,}$`)
	langPat         = regexp.MustCompile(`^[a-z]{2,3}(_[A-Z]{2})?$`)
	apiVersionPat   = regexp.MustCompile(`^v\d{1,3}\.\d$`)
)

// getWhatsAppSettings: everything except the token, of which only the masked hint is returned.
func (s *Server) getWhatsAppSettings(c *fiber.Ctx) error {
	var st WhatsAppSettings
	if err := s.db.First(&st, 1).Error; err != nil {
		if isNotFound(err) {
			return c.JSON(fiber.Map{"configured": false})
		}
		return err
	}
	business := ""
	if st.BusinessAccountID != nil {
		business = *st.BusinessAccountID
	}
	hint := ""
	if st.AccessToken != "" {
		hint = maskToken(st.AccessToken)
	}
	return c.JSON(fiber.Map{"configured": true, "settings": fiber.Map{
		"tokenHint": hint, "phoneNumberId": st.PhoneNumberID, "businessAccountId": business, "apiVersion": st.APIVersion,
		"templateLanguage": st.TemplateLanguage, "absenceTemplate": st.AbsenceTemplate, "announcementTemplate": st.AnnouncementTemplate,
		"homeworkTemplate": st.HomeworkTemplate, "updatedAt": st.UpdatedAt,
	}})
}

type whatsAppBody struct {
	AccessToken          string `json:"accessToken"`
	PhoneNumberID        string `json:"phoneNumberId"`
	BusinessAccountID    string `json:"businessAccountId"`
	APIVersion           string `json:"apiVersion"`
	TemplateLanguage     string `json:"templateLanguage"`
	AbsenceTemplate      string `json:"absenceTemplate"`
	AnnouncementTemplate string `json:"announcementTemplate"`
	HomeworkTemplate     string `json:"homeworkTemplate"`
}

// saveWhatsAppSettings: an empty access token keeps the saved one. The token is never echoed back.
func (s *Server) saveWhatsAppSettings(c *fiber.Ctx) error {
	var b whatsAppBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	b.AccessToken, b.PhoneNumberID, b.BusinessAccountID = strings.TrimSpace(b.AccessToken), strings.TrimSpace(b.PhoneNumberID), strings.TrimSpace(b.BusinessAccountID)
	b.APIVersion, b.TemplateLanguage = strings.TrimSpace(b.APIVersion), strings.TrimSpace(b.TemplateLanguage)
	b.AbsenceTemplate, b.AnnouncementTemplate, b.HomeworkTemplate = strings.TrimSpace(b.AbsenceTemplate), strings.TrimSpace(b.AnnouncementTemplate), strings.TrimSpace(b.HomeworkTemplate)

	v := newValidation()
	if b.AccessToken != "" && !tokenPat.MatchString(b.AccessToken) {
		v.field("accessToken", "Anahtar boşluksuz ve en az 20 karakter olmalı. Meta'dan kopyalayıp yapıştırın.")
	}
	if !idPat.MatchString(b.PhoneNumberID) {
		v.field("phoneNumberId", "Telefon numarası kimliği yalnızca rakamdan oluşur (telefon numarasının kendisi değil).")
	}
	if b.BusinessAccountID != "" && !idPat.MatchString(b.BusinessAccountID) {
		v.field("businessAccountId", "İşletme hesabı kimliği yalnızca rakamdan oluşur.")
	}
	if !langPat.MatchString(b.TemplateLanguage) {
		v.field("templateLanguage", "Dil kodu örn. tr veya en_US olmalı.")
	}
	for field, value := range map[string]string{"absenceTemplate": b.AbsenceTemplate, "announcementTemplate": b.AnnouncementTemplate, "homeworkTemplate": b.HomeworkTemplate} {
		if !templateNamePat.MatchString(value) {
			v.field(field, "Yalnızca küçük harf, rakam ve alt çizgi (örn. devamsizlik_bildirimi).")
		}
	}
	if !apiVersionPat.MatchString(b.APIVersion) {
		v.field("apiVersion", "API sürümü örn. v27.0 biçiminde olmalı.")
	}
	var stored WhatsAppSettings
	hasStored := s.db.First(&stored, 1).Error == nil
	token := b.AccessToken
	if token == "" && hasStored {
		token = stored.AccessToken
	}
	if token == "" && !v.has("accessToken") {
		v.field("accessToken", "Erişim anahtarını girin.")
	}
	if !v.ok() {
		return v.respond(c)
	}

	var business *string
	if b.BusinessAccountID != "" {
		business = &b.BusinessAccountID
	}
	user := userOf(c)
	err := s.db.Exec(
		`INSERT INTO whatsapp_settings (id, access_token, phone_number_id, business_account_id, api_version, template_language,
		   absence_template, announcement_template, homework_template, updated_by, updated_at)
		 VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now','localtime'))
		 ON CONFLICT (id) DO UPDATE SET access_token = excluded.access_token, phone_number_id = excluded.phone_number_id,
		   business_account_id = excluded.business_account_id, api_version = excluded.api_version, template_language = excluded.template_language,
		   absence_template = excluded.absence_template, announcement_template = excluded.announcement_template,
		   homework_template = excluded.homework_template, updated_by = excluded.updated_by, updated_at = excluded.updated_at`,
		token, b.PhoneNumberID, business, b.APIVersion, b.TemplateLanguage, b.AbsenceTemplate, b.AnnouncementTemplate, b.HomeworkTemplate, user.ID).Error
	if err != nil {
		return err
	}
	return s.getWhatsAppSettings(c)
}

// removeWhatsAppSettings disconnects WhatsApp; notifications go back to sms: links.
func (s *Server) removeWhatsAppSettings(c *fiber.Ctx) error {
	if err := s.db.Where("id = 1").Delete(&WhatsAppSettings{}).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

// testWhatsAppConnection sends read-only requests to Meta; it never messages a guardian.
func (s *Server) testWhatsAppConnection(c *fiber.Ctx) error {
	cfg, err := s.whatsAppConfig()
	if err != nil {
		return err
	}
	if cfg == nil {
		return c.JSON(ConnectionCheck{Message: "Önce erişim anahtarını ve telefon numarası kimliğini kaydedin.", Details: []string{}})
	}
	return c.JSON(s.checkWhatsAppConnection(cfg))
}

// ---------- notifications ----------

func (s *Server) notificationStatus(c *fiber.Ctx) error {
	cfg, err := s.whatsAppConfig()
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"whatsappEnabled": cfg != nil})
}

type failure struct {
	Name  string `json:"firstName"`
	Error string `json:"error"`
}

type stopped struct {
	Error          string `json:"error"`
	RemainingCount int    `json:"remainingCount"`
}

// deliveryReport is the result of a send run. A fatal error (token, template, account) stops the run early.
type deliveryReport struct {
	SentCount int       `json:"sentCount"`
	Failures  []failure `json:"failures"`
	Stopped   *stopped  `json:"stopped,omitempty"`
}

func (s *Server) saveNotification(u *User, n Notification) error {
	n.SenderID = &u.ID
	return s.db.Create(&n).Error
}

func resultOf(r deliveryResult) (string, *string) {
	if r.Success {
		return "sent", nil
	}
	return "failed", &r.Error
}

func buildAbsenceMessage(fullName, date, institution string) string {
	return fmt.Sprintf("Sayın veli, öğrenciniz %s %s tarihinde kurumumuza gelmemiştir. %s", fullName, formatShortDate(date), institution)
}

type absenceSendBody struct {
	ClassroomID int64  `json:"classroomId"`
	Date        string `json:"date"`
	// GuardianIDs are "<studentId>-<guardianId>" pairs of the checked boxes.
	GuardianIDs []string `json:"guardianIds"`
}

// sendAbsenceWhatsApp sends the absence template to the chosen guardians of absent students.
func (s *Server) sendAbsenceWhatsApp(c *fiber.Ctx) error {
	u := userOf(c)
	var b absenceSendBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	if !isValidDate(b.Date) {
		return fiber.NewError(fiber.StatusBadRequest, "Geçersiz tarih.")
	}
	ok, err := canAccessClassroom(s.db, u, b.ClassroomID)
	if err != nil {
		return err
	}
	if !ok {
		return fail(c, fiber.StatusForbidden, "Bu sınıf için yetkiniz yok.")
	}
	cfg, err := s.whatsAppConfig()
	if err != nil {
		return err
	}
	if cfg == nil {
		return fail(c, fiber.StatusConflict, whatsAppNotConfigured)
	}
	institution, _ := s.institutionName()

	var students []struct {
		ID        int64
		FirstName string
		LastName  string
	}
	err = s.db.Raw(`SELECT o.id, o.first_name, o.last_name FROM attendance_records y JOIN students o ON o.id = y.student_id
		WHERE o.class_id = ? AND y.date = ? AND y.status = 'absent'`, b.ClassroomID, b.Date).Scan(&students).Error
	if err != nil {
		return err
	}
	selected := map[string]bool{}
	for _, id := range b.GuardianIDs {
		selected[id] = true
	}
	type item struct {
		studentID int64
		fullName  string
		guardian  Guardian
	}
	var queue []item
	for _, st := range students {
		guardians, err := listStudentGuardians(s.db, st.ID)
		if err != nil {
			return err
		}
		for _, g := range guardians {
			if selected[fmt.Sprintf("%d-%d", st.ID, g.ID)] {
				queue = append(queue, item{st.ID, st.FirstName + " " + st.LastName, g})
			}
		}
	}
	if len(queue) == 0 {
		return formFail(c, "Alıcı seçilmedi. En az bir velinin kutusunu işaretleyin.")
	}

	report := deliveryReport{Failures: []failure{}}
	for i, it := range queue {
		r := s.sendTemplate(cfg, it.guardian.Phone, TemplateAbsence, []string{toSingleLine(it.fullName), formatShortDate(b.Date), toSingleLine(institution)})
		result, errText := resultOf(r)
		guardianID, studentID, date := it.guardian.ID, it.studentID, b.Date
		if err := s.saveNotification(u, Notification{GuardianID: &guardianID, StudentID: &studentID, Phone: it.guardian.Phone,
			Message: buildAbsenceMessage(it.fullName, b.Date, institution), Type: "absence", Channel: "whatsapp", RelatedDate: &date, Result: result, Error: errText}); err != nil {
			return err
		}
		switch {
		case r.Success:
			report.SentCount++
		case r.Fatal:
			// The same error would hit every later guardian; stop instead of sending useless requests.
			report.Stopped = &stopped{Error: r.Error, RemainingCount: len(queue) - i - 1}
		default:
			report.Failures = append(report.Failures, failure{Name: fmt.Sprintf("%s %s (%s)", it.guardian.FirstName, it.guardian.LastName, it.fullName), Error: r.Error})
		}
		if report.Stopped != nil {
			break
		}
	}
	return c.JSON(report)
}

// bulkSource is the text and recipients of a bulk notification (announcement or homework).
type bulkSource struct {
	Type           TemplateType `json:"type"`
	Title          string       `json:"title"`
	Message        string       `json:"message"`
	AnnouncementID *int64       `json:"announcementId"`
	Parameters     []string     `json:"-"`
	Recipients     []Recipient  `json:"recipients"`
}

func (s *Server) loadBulkSource(c *fiber.Ctx, announcementID, lessonLogID int64) (*bulkSource, error) {
	u := userOf(c)
	institution, _ := s.institutionName()
	switch {
	case announcementID != 0:
		var a Announcement
		if err := s.db.First(&a, announcementID).Error; err != nil {
			if isNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		if !u.isAdmin() && (a.AuthorID == nil || *a.AuthorID != u.ID) {
			return nil, nil
		}
		var ids []int64
		if err := s.db.Model(&AnnouncementClass{}).Where("announcement_id = ?", a.ID).Pluck("class_id", &ids).Error; err != nil {
			return nil, err
		}
		recipients, err := listClassroomGuardians(s.db, ids, a.IsInstitutionWide == 1)
		if err != nil {
			return nil, err
		}
		id := a.ID
		return &bulkSource{Type: TemplateAnnouncement, Title: a.Title, Message: a.Body, AnnouncementID: &id,
			Parameters: []string{toSingleLine(institution), toSingleLine(a.Body)}, Recipients: recipients}, nil
	case lessonLogID != 0:
		var l struct {
			ClassroomID int64
			Date        string
			Homework    *string
			TeacherID   int64
			Subject     string
		}
		err := s.db.Raw(`SELECT dk.class_id AS classroom_id, dk.date, dk.homework, dk.teacher_id, d.name AS subject
			FROM lesson_logs dk JOIN subjects d ON d.id = dk.subject_id WHERE dk.id = ?`, lessonLogID).Scan(&l).Error
		if err != nil {
			return nil, err
		}
		if l.Homework == nil || *l.Homework == "" || (!u.isAdmin() && l.TeacherID != u.ID) {
			return nil, nil
		}
		recipients, err := listClassroomGuardians(s.db, []int64{l.ClassroomID}, false)
		if err != nil {
			return nil, err
		}
		date := formatShortDate(l.Date)
		return &bulkSource{Type: TemplateHomework, Title: l.Subject + " ödevi",
			Message:    strings.TrimSpace(fmt.Sprintf("Sayın veli, %s %s ödevi: %s %s", date, l.Subject, *l.Homework, institution)),
			Parameters: []string{date, toSingleLine(l.Subject), toSingleLine(*l.Homework), toSingleLine(institution)}, Recipients: recipients}, nil
	}
	return nil, nil
}

func sourceIDs(c *fiber.Ctx) (announcement, lesson int64) {
	return int64(c.QueryInt("announcementId", 0)), int64(c.QueryInt("lessonLogId", 0))
}

// bulkSource previews the message and recipients (used by the sms: link flow when WhatsApp is not set up).
func (s *Server) bulkSource(c *fiber.Ctx) error {
	a, l := sourceIDs(c)
	src, err := s.loadBulkSource(c, a, l)
	if err != nil {
		return err
	}
	if src == nil {
		return fail(c, fiber.StatusNotFound, "Kayıt bulunamadı veya yetkiniz yok.")
	}
	return c.JSON(src)
}

type bulkSendBody struct {
	AnnouncementID int64 `json:"announcementId"`
	LessonLogID    int64 `json:"lessonLogId"`
}

// sendBulkWhatsApp sends an announcement or homework to every recipient over WhatsApp.
func (s *Server) sendBulkWhatsApp(c *fiber.Ctx) error {
	u := userOf(c)
	var b bulkSendBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	cfg, err := s.whatsAppConfig()
	if err != nil {
		return err
	}
	if cfg == nil {
		return fail(c, fiber.StatusConflict, whatsAppNotConfigured)
	}
	src, err := s.loadBulkSource(c, b.AnnouncementID, b.LessonLogID)
	if err != nil {
		return err
	}
	if src == nil {
		return fail(c, fiber.StatusNotFound, "Kayıt bulunamadı veya yetkiniz yok.")
	}
	if len(src.Recipients) == 0 {
		return formFail(c, "Bildirim alacak kayıtlı veli yok.")
	}
	report := deliveryReport{Failures: []failure{}}
	for i, rcp := range src.Recipients {
		r := s.sendTemplate(cfg, rcp.Phone, src.Type, src.Parameters)
		result, errText := resultOf(r)
		guardianID := rcp.GuardianID
		if err := s.saveNotification(u, Notification{GuardianID: &guardianID, AnnouncementID: src.AnnouncementID, Phone: rcp.Phone,
			Message: src.Message, Type: string(src.Type), Channel: "whatsapp", Result: result, Error: errText}); err != nil {
			return err
		}
		switch {
		case r.Success:
			report.SentCount++
		case r.Fatal:
			report.Stopped = &stopped{Error: r.Error, RemainingCount: len(src.Recipients) - i - 1}
		default:
			report.Failures = append(report.Failures, failure{Name: rcp.Name, Error: r.Error})
		}
		if report.Stopped != nil {
			break
		}
	}
	return c.JSON(report)
}

type smsOpenedBody struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	Recipients []struct {
		GuardianID int64  `json:"guardianId"`
		Phone      string `json:"phone"`
	} `json:"recipients"`
	StudentID      int64  `json:"studentId"`
	AnnouncementID int64  `json:"announcementId"`
	RelatedDate    string `json:"relatedDate"`
}

// recordSmsOpened logs that an sms: link was opened (delivery cannot be verified).
func (s *Server) recordSmsOpened(c *fiber.Ctx) error {
	u := userOf(c)
	var b smsOpenedBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	if b.Type != "absence" && b.Type != "announcement" && b.Type != "homework" {
		return fiber.NewError(fiber.StatusBadRequest, "Geçersiz bildirim türü.")
	}
	msg := b.Message
	if r := []rune(msg); len(r) > 2000 {
		msg = string(r[:2000])
	}
	recipients := b.Recipients
	if len(recipients) > 50 {
		recipients = recipients[:50]
	}
	var studentID, announcementID *int64
	var relatedDate *string
	if b.StudentID != 0 {
		studentID = &b.StudentID
	}
	if b.AnnouncementID != 0 {
		announcementID = &b.AnnouncementID
	}
	if b.RelatedDate != "" {
		relatedDate = &b.RelatedDate
	}
	for _, rcp := range recipients {
		guardianID := rcp.GuardianID
		if err := s.saveNotification(u, Notification{GuardianID: &guardianID, StudentID: studentID, AnnouncementID: announcementID, Phone: rcp.Phone,
			Message: msg, Type: b.Type, Channel: "sms", RelatedDate: relatedDate, Result: "opened"}); err != nil {
			return err
		}
	}
	return c.JSON(fiber.Map{"recorded": len(recipients)})
}
