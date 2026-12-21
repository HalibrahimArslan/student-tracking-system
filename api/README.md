# Go Fiber API

`src/lib/actions` altındaki Server Action'ların Go (Fiber v2 + GORM) karşılığı. Next.js ile **aynı SQLite dosyasını** ve aynı
oturum/şifre biçimini kullanır; ikisi yan yana çalışabilir.

- Şemayı Next.js uygulaması yönetir (`src/lib/db.ts` → `MIGRATIONS`). GORM'da `AutoMigrate` kullanılmaz; modeller
  (`internal/api/models.go`) mevcut tablolara bağlanır. Başlangıçta `PRAGMA user_version >= 5` aranır.
- SQLite sürücüsü `github.com/glebarez/sqlite` (saf Go, cgo gerekmez).
- Oturum çerezi (`session`) ve scrypt şifre biçimi Next.js ile aynıdır.

```bash
cd api
DB_PATH=../data/ogrenci-takip.db PORT=8080 go run ./cmd/server
```

| Ortam değişkeni | Anlamı |
| --- | --- |
| `DB_PATH` | SQLite dosyası (varsayılan `../data/ogrenci-takip.db`) |
| `PORT` | Dinlenecek port (varsayılan `8080`) |
| `CORS_ORIGINS` | Virgülle ayrılmış izinli origin'ler (boşsa CORS kapalı) |
| `WHATSAPP_API_BASE` | Yalnızca yerel test için sahte Meta sunucusu |

Hatalı istek yanıtları: `422 {"formErrors": [...], "fieldErrors": {"alan": ["mesaj"]}}` (Conform ile aynı biçim),
diğerleri `{"message": "..."}`. 401 oturum yok, 403 yetki yok, 409 kurulum tamamlanmadı / çakışma.

## Uçlar (`/api/v1`)

Herkes (oturum gerekir; öğretmen yalnızca kendi sınıflarını görür):

| | |
| --- | --- |
| `GET /auth/status` (açık), `POST /auth/setup` (açık), `POST /auth/login` (açık) | kurulum ve giriş |
| `POST /auth/logout`, `GET /auth/me`, `PUT /auth/password` | oturum |
| `GET /periods/active`, `/classrooms`, `/subjects`, `/schools`, `/dashboard?date=` | listeler |
| `GET /classrooms/:id/students`, `GET /classrooms/:id/attendance?date=` | sınıf |
| `PUT /classrooms/:id/attendance/:date` | yoklama `{"records": {"<öğrenciId>": "absent"}}` |
| `GET /attendance/absent?date=`, `GET /students/:id` | devamsızlar, öğrenci kartı |
| `GET/POST /lessons`, `PUT/DELETE /lessons/:id` | ders kayıtları |
| `POST /announcements` | duyuru |
| `POST /notifications/absence-whatsapp`, `/bulk-whatsapp`, `/sms-opened`; `GET /notifications/status`, `/bulk-source` | veli bildirimi |

Yalnızca yönetici:

| | |
| --- | --- |
| `GET/PUT /institution`, `GET /overview` | kurum |
| `GET/POST /users`, `PUT /users/:id` | kullanıcılar |
| `POST /classrooms`, `PUT/DELETE /classrooms/:id` | sınıflar |
| `POST /subjects`, `POST /subjects/samples`, `DELETE /subjects/:id` | dersler |
| `GET /periods`, `PUT /periods/active`, `POST /periods/rollover` | dönemler |
| `PUT /schools/:id`, `POST /schools/:id/merge`, `DELETE /schools/:id` | okullar |
| `GET/POST /students`, `PUT /students/:id`, `POST /students/:id/toggle-active` | öğrenciler (`GET`: durum paneli) |
| `POST /students/:id/guardians`, `PUT/DELETE /students/:id/guardians/:guardianId` | veliler |
| `GET/PUT/DELETE /whatsapp`, `POST /whatsapp/test` | WhatsApp ayarları (anahtar yalnızca maskeli döner) |

Server Action'lardaki `redirect`/`setFlash`/`revalidatePath` istemci işidir; API bunların yerine sonucu (`id`, `absentCount`,
`notifyHomework`) döner, yönlendirmeyi istemci yapar.
