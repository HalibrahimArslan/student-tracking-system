package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// WhatsApp Business (Meta Cloud API) approved-template delivery. Port of src/lib/whatsapp.ts.
// Settings live in the whatsapp_settings table; the access token never leaves the server (only a masked hint does).

const (
	defaultGraphAddress = "https://graph.facebook.com"
	requestTimeout      = 15 * time.Second
)

type TemplateType string

const (
	TemplateAbsence      TemplateType = "absence"
	TemplateAnnouncement TemplateType = "announcement"
	TemplateHomework     TemplateType = "homework"
)

var templateLabels = map[TemplateType]string{TemplateAbsence: "Devamsızlık", TemplateAnnouncement: "Duyuru", TemplateHomework: "Ödev"}

type WhatsAppConfig struct {
	AccessToken       string
	PhoneNumberID     string
	BusinessAccountID string
	APIVersion        string
	TemplateLanguage  string
	Templates         map[TemplateType]string
}

// whatsAppConfig returns the saved settings, or nil when WhatsApp is not configured (the app then falls back to sms: links).
func (s *Server) whatsAppConfig() (*WhatsAppConfig, error) {
	var st WhatsAppSettings
	err := s.db.First(&st, 1).Error
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if st.AccessToken == "" || st.PhoneNumberID == "" {
		return nil, nil
	}
	cfg := &WhatsAppConfig{
		AccessToken: st.AccessToken, PhoneNumberID: st.PhoneNumberID, APIVersion: st.APIVersion, TemplateLanguage: st.TemplateLanguage,
		Templates: map[TemplateType]string{TemplateAbsence: st.AbsenceTemplate, TemplateAnnouncement: st.AnnouncementTemplate, TemplateHomework: st.HomeworkTemplate},
	}
	if st.BusinessAccountID != nil {
		cfg.BusinessAccountID = *st.BusinessAccountID
	}
	return cfg, nil
}

// maskToken: "••••abcd", only the last 4 characters of the token.
func maskToken(token string) string {
	r := []rune(token)
	if len(r) > 4 {
		r = r[len(r)-4:]
	}
	return "••••" + string(r)
}

// ---------- Meta error codes → plain Turkish ----------

type graphError struct {
	Message      string `json:"message"`
	Code         int    `json:"code"`
	ErrorSubcode int    `json:"error_subcode"`
	ErrorData    struct {
		Details string `json:"details"`
	} `json:"error_data"`
}

// After a fatal error later recipients cannot be reached either, so a bulk send stops.
var fatalCodes = map[int]bool{0: true, 3: true, 10: true, 190: true, 200: true, 131031: true, 131042: true, 132000: true, 132001: true,
	132005: true, 132007: true, 132012: true, 132015: true, 132016: true, 133010: true, 368: true}

var errorMessages = map[int]string{
	0:      "Erişim anahtarı geçersiz.",
	3:      "Uygulamanın bu işlem için izni yok.",
	10:     "Erişim anahtarının gerekli izni yok (whatsapp_business_messaging).",
	190:    "Erişim anahtarı geçersiz veya süresi dolmuş. Yeni kalıcı anahtar girin.",
	200:    "Erişim anahtarının bu hesap için izni yok.",
	4:      "Meta istek sınırı aşıldı. Biraz sonra tekrar deneyin.",
	80007:  "Meta istek sınırı aşıldı. Biraz sonra tekrar deneyin.",
	130429: "Saniyedeki mesaj sınırı aşıldı. Biraz sonra tekrar deneyin.",
	131056: "Bu numaraya kısa sürede çok mesaj gönderildi. Biraz sonra tekrar deneyin.",
	131026: "Veli numarası WhatsApp kullanmıyor veya mesajı alamıyor.",
	131047: "Serbest mesaj gönderilemez; onaylı şablon gerekli.",
	131049: "Meta bu mesajı iletmedi (aynı kişiye çok sayıda pazarlama mesajı).",
	131031: "WhatsApp Business hesabı kilitli veya askıya alınmış.",
	131042: "Meta ödeme yönteminde sorun var (WhatsApp Yöneticisi → Ödeme ayarları).",
	131008: "Şablon parametresi eksik.",
	131009: "Şablon parametresi geçersiz.",
	132000: "Şablondaki parametre sayısı uygulamanınkiyle uyuşmuyor. Şablon metnini docs/WHATSAPP.md ile karşılaştırın.",
	132001: "Şablon bulunamadı veya bu dilde onaylı değil. Şablon adını ve dilini kontrol edin.",
	132005: "Parametreler eklenince şablon metni çok uzun oluyor.",
	132007: "Şablon içeriği Meta politikasına uymuyor.",
	132012: "Şablon parametre biçimi uyuşmuyor.",
	132015: "Şablon duraklatıldı (düşük kalite puanı).",
	132016: "Şablon devre dışı bırakıldı.",
	133010: "Telefon numarası WhatsApp Cloud API'ye kayıtlı değil.",
	368:    "WhatsApp hesabı politika ihlali nedeniyle geçici olarak engellendi.",
}

const unknownObject = "Kimlik numarası hatalı ya da erişim anahtarının bu kayda erişimi yok. Telefon numarası ve işletme hesabı kimliklerini kontrol edin."

type graphFailure struct {
	Error string
	Fatal bool
}

func describeGraphError(e *graphError, status int) graphFailure {
	if e == nil {
		if status == http.StatusUnauthorized {
			return graphFailure{errorMessages[190], true}
		}
		return graphFailure{fmt.Sprintf("Meta yanıtı anlaşılamadı (HTTP %d).", status), status < 500}
	}
	if e.Code == 100 && e.ErrorSubcode == 33 {
		return graphFailure{unknownObject + " (kod 100)", true}
	}
	if known, ok := errorMessages[e.Code]; ok {
		return graphFailure{fmt.Sprintf("%s (kod %d)", known, e.Code), fatalCodes[e.Code]}
	}
	detail := e.ErrorData.Details
	if detail == "" {
		detail = e.Message
	}
	if detail == "" {
		detail = "Bilinmeyen hata"
	}
	return graphFailure{fmt.Sprintf("%s (kod %d)", detail, e.Code), fatalCodes[e.Code]}
}

func describeNetworkError(err error) graphFailure {
	if errors.Is(err, context.DeadlineExceeded) {
		return graphFailure{"Meta'ya ulaşılamadı (zaman aşımı). İnternet bağlantısını kontrol edin.", true}
	}
	return graphFailure{"Meta'ya ulaşılamadı: " + err.Error(), true}
}

// callGraph performs one Graph API request; the decoded body is returned for 2xx answers without an error object.
func (s *Server) callGraph(cfg *WhatsAppConfig, path string, body any, out any) *graphFailure {
	base := s.cfg.WhatsAppAPIBase
	if base == "" {
		base = defaultGraphAddress
	}
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	method := http.MethodGet
	var reader *bytes.Reader
	if body != nil {
		method = http.MethodPost
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, fmt.Sprintf("%s/%s/%s", base, cfg.APIVersion, path), reader)
	if err != nil {
		f := describeNetworkError(err)
		return &f
	}
	req.Header.Set("Authorization", "Bearer "+cfg.AccessToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		f := describeNetworkError(err)
		return &f
	}
	defer resp.Body.Close()

	var envelope struct {
		Error *graphError `json:"error"`
	}
	var raw bytes.Buffer
	_, _ = raw.ReadFrom(resp.Body)
	parseErr := json.Unmarshal(raw.Bytes(), &envelope)
	if resp.StatusCode/100 == 2 && parseErr == nil && envelope.Error == nil {
		if out != nil {
			_ = json.Unmarshal(raw.Bytes(), out)
		}
		return nil
	}
	if parseErr != nil {
		envelope.Error = nil
	}
	f := describeGraphError(envelope.Error, resp.StatusCode)
	return &f
}

// ---------- sending ----------

type deliveryResult struct {
	Success   bool
	MessageID string
	Error     string
	Fatal     bool
}

// sendTemplate fills the template's {{1}}, {{2}}… with parameters in order (see docs/WHATSAPP.md).
func (s *Server) sendTemplate(cfg *WhatsAppConfig, phone string, kind TemplateType, parameters []string) deliveryResult {
	params := make([]map[string]string, len(parameters))
	for i, p := range parameters {
		params[i] = map[string]string{"type": "text", "text": p}
	}
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                toInternationalPhone(phone),
		"type":              "template",
		"template": map[string]any{
			"name":       cfg.Templates[kind],
			"language":   map[string]string{"code": cfg.TemplateLanguage},
			"components": []map[string]any{{"type": "body", "parameters": params}},
		},
	}
	var out struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if f := s.callGraph(cfg, url.PathEscape(cfg.PhoneNumberID)+"/messages", payload, &out); f != nil {
		return deliveryResult{Error: f.Error, Fatal: f.Fatal}
	}
	if len(out.Messages) == 0 || out.Messages[0].ID == "" {
		return deliveryResult{Error: "Meta mesaj kimliği döndürmedi."}
	}
	return deliveryResult{Success: true, MessageID: out.Messages[0].ID}
}

// ---------- connection test (read only; sends no message) ----------

type ConnectionCheck struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

var templateStatusLabels = map[string]string{"APPROVED": "onaylı", "PENDING": "onay bekliyor", "REJECTED": "reddedildi", "PAUSED": "duraklatıldı", "DISABLED": "devre dışı", "IN_APPEAL": "itirazda"}
var qualityLabels = map[string]string{"GREEN": "yüksek", "YELLOW": "orta", "RED": "düşük"}

func (s *Server) checkWhatsAppConnection(cfg *WhatsAppConfig) ConnectionCheck {
	var phone struct {
		DisplayPhoneNumber string `json:"display_phone_number"`
		VerifiedName       string `json:"verified_name"`
		QualityRating      string `json:"quality_rating"`
	}
	path := url.PathEscape(cfg.PhoneNumberID) + "?fields=display_phone_number,verified_name,quality_rating,name_status"
	if f := s.callGraph(cfg, path, nil, &phone); f != nil {
		return ConnectionCheck{Message: "Bağlantı kurulamadı. " + f.Error, Details: []string{}}
	}
	details := []string{}
	if label, ok := qualityLabels[phone.QualityRating]; ok {
		details = append(details, "Numara kalite puanı: "+label+".")
	}
	success := true
	if cfg.BusinessAccountID != "" {
		var list struct {
			Data []struct {
				Name     string `json:"name"`
				Language string `json:"language"`
				Status   string `json:"status"`
			} `json:"data"`
		}
		if f := s.callGraph(cfg, url.PathEscape(cfg.BusinessAccountID)+"/message_templates?fields=name,language,status&limit=200", nil, &list); f != nil {
			success = false
			details = append(details, "Şablonlar okunamadı: "+f.Error+" İşletme hesabı kimliğini kontrol edin.")
		} else {
			for _, kind := range []TemplateType{TemplateAbsence, TemplateAnnouncement, TemplateHomework} {
				name := cfg.Templates[kind]
				found := false
				for _, t := range list.Data {
					if t.Name != name || t.Language != cfg.TemplateLanguage {
						continue
					}
					found = true
					if t.Status != "APPROVED" {
						success = false
						label := templateStatusLabels[t.Status]
						if label == "" {
							label = t.Status
						}
						details = append(details, fmt.Sprintf("%s şablonu (%s) %s.", templateLabels[kind], name, label))
					} else {
						details = append(details, fmt.Sprintf("%s şablonu (%s) onaylı.", templateLabels[kind], name))
					}
					break
				}
				if !found {
					success = false
					details = append(details, fmt.Sprintf("%s şablonu (%s, %s) bulunamadı.", templateLabels[kind], name, cfg.TemplateLanguage))
				}
			}
		}
	} else {
		details = append(details, "İşletme hesabı kimliği girilmediği için şablonların onay durumu kontrol edilmedi.")
	}

	who := cfg.PhoneNumberID
	switch {
	case phone.VerifiedName != "" && phone.DisplayPhoneNumber != "":
		who = phone.VerifiedName + " · " + phone.DisplayPhoneNumber
	case phone.VerifiedName != "":
		who = phone.VerifiedName
	case phone.DisplayPhoneNumber != "":
		who = phone.DisplayPhoneNumber
	}
	msg := fmt.Sprintf("Bağlantı başarılı: %s.", who)
	if !success {
		msg = fmt.Sprintf("Numaraya bağlanıldı (%s), ancak şablonlarda sorun var.", who)
	}
	return ConnectionCheck{Success: success, Message: msg, Details: details}
}
