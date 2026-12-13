# Öğrenci Takip – Ekranlar

Uygulamadaki ekranların düzeni, durumları ve kuralları. Kod karşılıkları parantez içinde (`src/app/...`).
Telefon öncelikli tasarlanmıştır; 768 px ve üstünde alt sekme çubuğu yerine sol menü görünür.

## Tasarım sistemi

Renk ve köşe değerleri `src/app/globals.css` (`@theme`, `@utility`), ortak bileşenler `src/components/ui.tsx` içindedir. Bileşen adları için `.claude/skills/component-naming`.

### Renkler

Her renk `light-dark(açık, koyu)` olarak tanımlıdır; hangisinin kullanılacağını `<html>` üzerindeki `color-scheme` seçer. Bileşenlerde `bg-white`, `text-white` ya da `gray-*`, `green-*` gibi sabit Tailwind renkleri kullanılmaz, yalnızca aşağıdaki token'lar kullanılır.

| Ad | Açık | Koyu | Kullanım |
| --- | --- | --- | --- |
| primary | #1D4ED8 | #60A5FA | Ana butonlar, seçili sekme, bağlantılar (açıkta beyaz üzerinde 6.7:1) |
| primary-dark | #1E40AF | #93C5FD | primary üzerine gelince |
| primary-soft | #DBEAFE | #172554 | Bilgi kutusu, rozet zemini |
| primary-ink | #1E3A8A | #BFDBFE | primary-soft üzerindeki metin |
| on-accent | #FFFFFF | #0B1220 | Dolu primary / durum zemini üzerindeki metin ve ikon |
| ink | #111827 | #E6EDF3 | Ana metin |
| ink-soft | #374151 | #C9D1D9 | İkincil koyu metin (seçim hapları, sayaçlar) |
| muted | #4B5563 | #9DA7B3 | Yardımcı metin, etiketler |
| faint | #6B7280 | #7D8590 | Yer tutucu, pasif gün |
| line | #D1D5DB | #30363D | Kart ve alan kenarlıkları |
| divider | #F3F4F6 | #21262D | Liste ayırıcıları |
| surface | #FFFFFF | #161B22 | Kartlar, listeler, menüler, alanlar |
| surface-muted | #F9FAFB | #0D1117 | Ekran zemini |
| present (Geldi) | #15803D | #4ADE80 | Yoklama G (`-soft` zemin, `-ink` metin) |
| absent (Gelmedi) | #B91C1C | #F87171 | Yoklama Y, hata, silme (`-soft`, `-ink`) |
| late (Geç) | #B45309 | #FBBF24 | Yoklama GK, uyarı (`-soft`, `-ink`) |
| excused (İzinli) | #6D28D9 | #A78BFA | Yoklama İ (`-soft`) |

Yoklama durumları yalnızca renkle değil harfle de ayrılır (G, Y, GK, İ).

Koyu temada gölgeler görünmediği için `shadow-card` ve `shadow-menu` ince bir kenar çizgisine döner. Gölge token'ları `--card-shadow` / `--menu-shadow` değişkenleri üzerinden gider; Tailwind sabit gölge değerlerini derlerken gömdüğü için koyu tema başka türlü bunlara ulaşamaz.

### Tema (açık / koyu)

- Kullanıcı menüsünde **Görünüm: Sistem / Açık / Koyu** seçimi (`ThemePicker`). Varsayılan "Sistem": cihazın ayarını izler.
- Seçim `theme` çerezinde bir yıl saklanır (`src/lib/theme.ts`). Kök layout çerezi okuyup `<html data-theme="light|dark">` olarak yazar; "Sistem"de öznitelik yoktur ve CSS `prefers-color-scheme`'e bakar. Sayfa ilk yanıtta doğru temayla gelir, yanıp sönme olmaz.
- Seçim değişince sayfa yenilenmez: `data-theme` ve tarayıcı çubuğu rengi (`theme-color`) anında güncellenir.
- `themeColor` statiktir (sayfalar önceden işlenebilsin diye): cihaz temasına göre iki değer verir, farklı bir tema seçilmişse `ThemePicker` yüklendikten sonra düzeltir.
- Giriş ve kurulum ekranlarında seçici yoktur; çerez varsa oradaki tema kullanılır, yoksa cihazınki.

### Tipografi ve ölçüler

| Stil | Boyut / satır | Ağırlık | Kullanım |
| --- | --- | --- | --- |
| title | 24 / 32 | 700 | Ekran başlığı |
| heading | 18 / 24 | 600 | Kart ve bölüm başlığı |
| body | 16 / 24 | 400 | Ana metin, liste satırı |
| label | 14 / 20 | 500 | Form etiketi, buton metni |
| caption | 12 / 16 | 400 | Yardımcı metin |

- Yazı tipi Inter (Türkçe karakterler için latin-ext).
- Boşluk ölçeği 4, 8, 12, 16, 24, 32. Ekran kenar boşluğu 16.
- Köşe: kart 12, buton ve alan 8, rozet hap.
- En küçük dokunma alanı 44x44; liste satırı en az 56; buton yüksekliği 48.

### Ortak bileşenler

| Bileşen | Tanım |
| --- | --- |
| PageHeader | Başlık, alt başlık, geri bağlantısı, sağda eylem |
| Card, Badge, Notice, ListRow | Kart (`surface`); durum rozeti (renk + metin); bilgi kutusu (`aria-live`); tüm satırı bağlantı olan liste satırı |
| TextField, TextArea, ChipGroup | Etiket üstte, yardım veya hata altta; hap şeklinde radyo / onay kutusu (JavaScript gerektirmez) |
| SubmitButton | Form gönderilirken pasifleşir, "Kaydediliyor…" gösterir |
| StickyActionBar | Formun altında sabit kaydet çubuğu (başparmak erişiminde) |
| ConfirmButton | Silme / pasife alma öncesi onay sorar |
| MaskedValue | TC ve adresi maskeli gösterir, "Göster" ile kısa süre açar |
| SmsButton | Telefonun mesaj uygulamasını alıcı ve metin dolu açar, kaydını tutar |
| EmptyState | İkon + cümle + (varsa) eylem |
| AppToaster | Başarı bildirimleri sonner toast'ı olarak: telefonda altta (sekme çubuğunun üstünde), masaüstünde sağ altta, 3,5 sn. Sayfada kalan formlar `useServerForm({ successMessage })`, yönlenen işlemler `setFlash()` ile gösterir. Form hataları toast olmaz, alanın yanında kalır. Mesajlarda kişisel veri olmaz. |
| Pagination | Uzun listelerin altında, sayfa başına 25 kayıt. "120 öğrenci içinden 26–50" sayacı; telefonda ‹ 2 / 5 ›, masaüstünde sayfa numaraları. Sayfa URL'de (`?page=2`); filtre, arama ya da sıralama değişince 1. sayfaya dönülür. Öğrenciler, Dersler, Duyurular, Bildirim geçmişi ve Öğrenci durumu ekranlarında; özet kartları ve CSV tüm kayıtları kapsar. |
| AppNavigation | Telefonda alt sekme çubuğu, masaüstünde sol menü |
| UserMenu, ThemePicker | Sağ üstte hesap menüsü: Profil, Görünüm (Sistem / Açık / Koyu), Çıkış yap |
| Icon | Lucide çizimleri (ISC), 24 birimlik ızgara, 2 px çizgi; 24 px (`size-6`) ya da 20 px (`size-5`) boyutta kullanılır |

## Akış

- Açılış: kurum yoksa → **Kurulum** (`/setup`); oturum yoksa → **Giriş** (`/login`); varsa role göre menü.
- Öğretmen menüsü: **Bugün · Öğrenciler · Dersler · Duyurular · Profil**
- Yönetici menüsü: **Panel · Öğrenciler · Dersler · Duyurular · Kurum**
- Masaüstü kenar menüsünde kurum adının altında aktif dönem adı görünür. Ana sayfadaki tarih satırında da aktif dönem adı yer alır.
- Yoklama (`/attendance/[classId]`) → gelmeyen varsa Velilere bildirim (`/notify/absence`)
- Öğrenciler (`/students`) → Öğrenci detayı (`/students/[id]`) → Öğrenci formu (`/students/[id]/edit`) / Veli formu (`/students/[id]/guardian`)
- Duyurular (`/announcements`) → Yeni duyuru → Toplu bildirim (`/notify/bulk?duyuru=`)

## Ortak ekranlar

### Kurulum (`/setup`, `SetupForm`)
Kurum adı (örn. Başarı Dershanesi) + yönetici ad, soyad, kullanıcı adı (3–30, küçük harf / rakam / nokta), şifre (en az 8) ve tekrarı.
Bilgi: "Tüm veriler yalnızca bu telefonda saklanır."

### Giriş (`/login`, `LoginForm`)
Kurum adı, kullanıcı adı, şifre (göster/gizle), "Giriş yap", "Şifremi unuttum" (→ "Şifrenizi kurum yöneticiniz sıfırlayabilir.").
Hatalar: "Kullanıcı adı veya şifre hatalı." · 5 hatada "Çok fazla deneme. 5 dakika sonra tekrar deneyin."

### Profil / Kurum (`/profile`, `/admin`)
Kullanıcı kartı, (yönetici) Kurum yönetimi bağlantıları, Şifre değiştir, Çıkış yap, sürüm.

## Öğretmen ekranları

### Bugün (`/`, öğretmen)
- "Günaydın, [Ad]" + tarih.
- Sınıf öğretmeni olduğu her sınıf için yoklama kartı: rozet "Alınmadı" / "Alındı · N devamsız", "Yoklama al" / "Yoklamayı düzenle", bildirim bekleyen varsa "N öğrencinin velisine bildirim gönder".
- Bugün gelmeyenler (rozet: Bildirildi / Bildirim bekliyor), bugünkü ders kayıtları + "+ Ders kaydı".
- Boş: "Size atanmış sınıf yok. Kurum yöneticinize başvurun."

### Yoklama al (`/attendance/[classId]`, `AttendanceForm`)
- Başlık "7-A · Yoklama", tarih (öğretmende yalnızca bugün; yönetici son 30 gün içinde ‹ › ile gezer).
- Özet şeridi: "N öğrenci · G · Y · GK · İ" + "Tümü geldi".
- Liste (öğrenci no sırasıyla): no, ad soyad, sağda 4 bölmeli G / Y / GK / İ düğmesi (her biri 44x44). "Gelmedi" satırı kırmızı zemin.
- Daha önce kaydedildiyse: "Bu yoklama 08:42'de kaydedildi. Değişiklikler güncellenir."
- Alt bar: "Yoklamayı kaydet". Gelmeyen varsa doğrudan Velilere bildirim ekranına geçer.
- Yetkisizse: "Bu sınıfın yoklamasını yalnızca sınıf öğretmeni veya yönetici alabilir."

### Velilere bildirim (`/notify/absence`, `AbsenceNotifier`)
- Yalnızca "Gelmedi" öğrenciler; her öğrenci kartında velileri ve onay kutuları (bildirim istemeyen veli soluk ve işaretsiz).
- Rozet: Bildirilmedi / WhatsApp ✓ / SMS açıldı ✓ / Gönderilemedi. Velisi yoksa "Kayıtlı veli telefonu yok, bu öğrenci atlanır."
- **WhatsApp ayarlıysa:** alt çubukta "WhatsApp ile gönder (N veli)"; sonuç ve hatalar sayfada listelenir (`DeliveryReportNotice`). Anahtar/şablon/hesap hatasında gönderim durur, kalan veli sayısı yazılır; yöneticiye WhatsApp ayarları bağlantısı, öğretmene "Kurum yöneticisine haber verin." gösterilir. Hiç veli seçilmediyse "Alıcı seçilmedi."
- **Ayarlı değilse:** düzenlenebilir mesaj + SMS sayacı + örnek mesaj; her öğrenci kartında "SMS uygulamasını aç (N veli)".

### Dersler ve ders kaydı (`/lessons`, `/lessons/new`, `/lessons/[id]`, `LessonForm`)
- Liste tarihe göre gruplu: "3. ders · Matematik · 7-A", alt satır konu ve ödev.
- Form: tarih, sınıf, ders, ders saati (1–8), "İşlenen konu" (zorunlu, ≤120), açıklama (≤1000), ödev (≤500), "Geçen dersin konusu: …".
- "Ödev varsa kaydettikten sonra velilere bildir" işaretliyse toplu bildirim ekranı açılır; kayıt ekranında "Ödevi bildir" bağlantısı da vardır.

### Duyurular (`/announcements`, `/announcements/new`, `/notify/bulk`, `AnnouncementForm`, `BulkNotifier`)
- Liste: başlık, hedef ("7-A" / "Tüm kurum"), tarih, "N bildirim".
- Yeni duyuru: başlık (≤80, mesaja eklenmez), mesaj + sayaç ("2 SMS olarak gidecek" uyarısı), Kime (hap seçim), "Alıcı: N veli".
- Onaydan sonra toplu bildirim: WhatsApp ayarlıysa tek tuşla herkese; değilse "Parti 1/4 · 15 alıcı" halinde SMS uygulaması.

## Yönetici ekranları

### Panel (`/`, yönetici)
Kurum adı + tarih ve aktif dönem adı; üç sayaç (Bugün devamsız, Yoklaması alınmadı, Bildirim bekleyen); sınıfların yoklama listesi (→ Yoklama); bugün gelmeyenler (→ Öğrenci detayı); bugün girilen dersler.
"Tüm sınıfların yoklaması alındı." bilgisi.

### Öğrenciler (`/students`)
"Öğrenci ekle", arama (ad, soyad, öğrenci no, TC son 4 hane), sınıf ve aktif / pasif filtresi.
Satır: ad soyad, alt satır sınıf · öğrenci no · maskeli TC.

### Öğrenci detayı (`/students/[id]`)
Başlıkta "Düzenle"; TC (maskeli, "Göster" 10 sn açık kalır), gittiği okul, anne-baba durumu, adres (ilçe / il, "Göster");
veliler (Ara, SMS, kaldır; satıra dokununca düzenle), "+ Veli ekle"; devamsızlık sayıları ve son kayıtlar; "Öğrenciyi pasife al".
Öğretmen görünümünde TC, adres ve aile durumu yoktur.

### Öğrenci formu (`/students/new`, `/students/[id]/edit`, `StudentForm`)

| Alan | Kural | Hata metni |
| --- | --- | --- |
| Öğrenci no | Zorunlu, 1–6 rakam | "Öğrenci numarasını girin." |
| Ad / Soyad | Zorunlu, 2–50, yalnızca harf | "Ad en az 2 harf olmalı." |
| TC kimlik no | 11 hane, ilk hane 0 değil, algoritma, benzersiz | "TC kimlik numarası geçersiz." / "Bu TC ile kayıtlı bir öğrenci var." |
| Gittiği okul | Zorunlu. Arama yapılabilen listeden seçilir; listede yoksa yazılan ad "… okulunu ekle" ile eklenir (en az 3 harf, baş harfler büyütülür, aynı okul farklı yazılsa da tekrar eklenmez) | "Öğrencinin gittiği okulu seçin ya da yazın." |
| Sınıf | Zorunlu | "Sınıf seçin." |
| Anne-baba durumu | Zorunlu | "Anne-baba durumunu seçin." |
| Adres | 10–300 karakter, sonuna ilçe / il | "Adres en az 10 karakter olmalı." |

TC algoritması: 1, 3, 5, 7, 9. hanelerin toplamının 7 katından 2, 4, 6, 8. hanelerin toplamı çıkarılır; 10'a bölümünden
kalan 10. haneyi verir. İlk 10 hanenin toplamının 10'a bölümünden kalan 11. haneyi verir.
Yeni öğrenci kaydedilince "Veli eklemek ister misiniz?" → Veli formu.

### Veli formu (`/students/[id]/guardian`, `GuardianForm`)
Ad, soyad, cep telefonu (05XX XXX XX XX, "Geçerli bir cep telefonu girin."), yakınlık, "Bildirim alsın" anahtarı.
Numara kayıtlıysa: "Bu numara [Ad] adına kayıtlı. Bu veliyi öğrenciye bağlamak ister misiniz?"

### Kurum yönetimi (`/admin/*`)
- **Ana sayfa (`/admin`):** başlık altında kurum adı. Özet: aktif dönem kartı (ad ve tarih aralığı, Dönemler'e gider) ile aktif öğrenci, sınıf ve öğretmen sayıları (her biri kendi ekranına gider; telefonda üçü tek satır). Veli bildirim şeridi: WhatsApp bağlıysa yeşil, değilse sarı "SMS ile gidiyor · WhatsApp'ı bağla"; WhatsApp ekranına (`/admin/whatsapp`) gider. Menü üç grupta: Öğrenciler ve sınıflar (Öğrenci durumu, Sınıflar, Okullar), Eğitim (Dönemler, Öğretmenler, Dersler), Kurum ve hesap (WhatsApp, Bildirim geçmişi, Kurum ayarları, Profilim). Satır alt metni kayıt varsa sayıyı ("5 sınıf"), yoksa ne yapılacağını gösterir.
- **Sınıflar:** ad (benzersiz) + sınıf öğretmeni; öğrencisi olan sınıf silinemez.
- **Okullar (`/admin/schools`, `/admin/schools/[id]`):** öğrencilerin gittiği okullar ve öğrenci sayıları (pasifler dahil). Okul sayfasında ad düzeltme (başka bir okulla aynı ada denk gelirse birleştirmeye yönlendirir), başka bir okulla birleştirme (öğrenciler taşınır, kayıt silinir; geri alınamaz) ve öğrencisi olmayan okulu silme. Yeni okul yalnızca öğrenci formundan eklenir.
- **Öğretmenler:** ad, soyad, kullanıcı adı, telefon, şifre, rol, aktif.
- **Dersler:** ekle / sil; "Örnek dersleri ekle" ile hazır liste.
- **Bildirim geçmişi:** tür filtresi; kanal (WhatsApp / SMS) ve sonuç; satıra dokununca metin ve hata.
- **Kurum ayarları:** kurum adı (mesaj sonuna eklenir), "WhatsApp ayarları" satırı (bağlı / bağlı değil), KVKK uyarısı.

### WhatsApp ayarları (`/admin/whatsapp`, `WhatsAppSettingsForm`, `WhatsAppTestButton`)
Yalnızca yönetici. Kurum ayarlarındaki "WhatsApp ayarları" satırından açılır; geri → Kurum ayarları.
- Üstte durum: "WhatsApp bağlı … Son değişiklik: …" (yeşil) veya "WhatsApp bağlı değil …" (sarı).
- Form: kalıcı erişim anahtarı (parola alanı; kayıtlıysa yalnızca `••••abcd` ipucu, boş bırakılırsa korunur), telefon numarası kimliği (rakam), işletme hesabı kimliği (isteğe bağlı), devamsızlık / duyuru / ödev şablon adları, şablon dili (`tr`), "Gelişmiş" içinde Graph API sürümü. Kaydet → "Kaydedildi."
- "Bağlantı testi": "Bağlantıyı test et" Meta'dan yalnızca numara bilgisini (ve işletme hesabı kimliği varsa şablon onay durumlarını) okur; sonuç yeşil/kırmızı bilgi kutusunda, ayrıntılar madde madde. Veliye mesaj gitmez.
- "WhatsApp bağlantısını kaldır" (onay sorar): kayıtlı bilgiler silinir, bildirimler SMS bağlantısına döner.
- Hatalar: alan altında kısa Türkçe mesaj (ör. "Telefon numarası kimliği yalnızca rakamdan oluşur").

### Dönemler (`/admin/periods`)
Aktif dönemin adı ve başlangıç/bitiş tarihleri düzenlenir. Tüm dönemler listesinde durum rozeti (Aktif / Arşiv), tarih aralığı, sınıf ve öğrenci sayısı görünür. “Yeni döneme geç” sihirbazını açar. Arşiv dönemine dokununca dönem özeti açılır.

### Arşiv dönem görünümü (`/admin/periods/[id]`)
Dönem adı, tarih aralığı ve Arşiv rozeti; sınıflar, öğretmen, öğrenci ve ayrılan sayıları, devam özeti ve ders kayıtları. Arşiv kayıtları salt okunurdur; yoklama, ders kaydı, sınıf veya duyuru değiştirilemez. Öğrenci durumu bağlantısı seçili dönemi açar.

### Yeni döneme geçiş sihirbazı (`/admin/periods/new`)
Tek sayfada dört bölüm: yeni dönem adı ve tarihleri; kopyalanacak sınıflar ve düzenlenebilir yeni adları (öğretmen korunur); aktarılacak veya ayrılacak öğrenciler; işlem özeti. Özet, kopyalanacak sınıf, aktarılacak öğrenci ve pasife alınacak öğrenci sayılarını gösterir. Onay kutusu ve yedek uyarısı vardır. Onaydan sonra mevcut dönem arşivlenir, yeni dönem etkinleşir; seçilmeyen sınıflardaki ve ayrılan olarak işaretlenen öğrenciler pasife alınır. İşlem geri alınamaz.

### Öğrenci durum paneli (`/admin/student-status`, yönetici)
Dönem (varsayılan aktif), sınıf, öğrenci durumu (aktif/pasif/tümü), devamsızlık eşiği ve ad/soyad/öğrenci no filtreleri URL'de tutulur. Özet kartları öğrenci sayısını, ortalama devam oranını, 10+ gün devamsızları ve velisi olmayanları gösterir. Sıralanabilir tabloda öğrenciye, sınıfa, G/Y/GK/İ sayılarına, devam oranına, son devamsızlık tarihine, bildirim ve veli durumuna yer verilir; satır öğrenci detayına gider. Filtreli liste CSV olarak indirilir. Telefonda tablo yerine öğrenci kartları görünür.

## İş kuralları

| Konu | Karar |
| --- | --- |
| Yoklamayı kim alır | Sınıf öğretmeni veya yönetici |
| Yoklama düzeltme | Öğretmen aynı gün, yönetici son 30 gün |
| Geç kalana / izinliye bildirim | Yok; yalnızca "Gelmedi" için |
| Bildirim zamanı | Yoklama kaydedilince bildirim ekranı hemen açılır |
| Bildirim kanalı | WhatsApp Business (ayarlıysa), değilse yoklamayı alanın telefonundaki mesaj uygulaması |
| Devamsızlık uyarısı | 10 gün ve üzeri kırmızı rozet |
| Sıralama | Öğrenci no |


## URL ve dönem adları

URL yolları ve sorgu parametreleri İngilizcedir. Eski yollar kalıcı yönlendirmelerle yeni rotalara taşınır. Masaüstü kenar menüsünde kurum adının altında aktif dönem adı; ana sayfada tarih satırında aktif dönem adı gösterilir. Arşiv dönemleri yalnızca görüntülenebilir.
