package api

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var (
	trUpper    = cases.Upper(language.Turkish)
	trLower    = cases.Lower(language.Turkish)
	spaceRun   = regexp.MustCompile(`\s+`)
	nonDigits  = regexp.MustCompile(`\D`)
	letterOnly = regexp.MustCompile(`^[A-Za-zÇĞİÖŞÜçğıöşüÂâÎîÛû' ]+$`)
	phonePat   = regexp.MustCompile(`^05\d{9}$`)
)

func upperTR(s string) string { return trUpper.String(s) }

// tidyName trims and collapses inner whitespace, keeping the user's capitalisation.
func tidyName(s string) string { return strings.TrimSpace(spaceRun.ReplaceAllString(s, " ")) }

// searchKey is the comparison key for Turkish names: case-, accent- and spacing-insensitive.
// Keep in sync with searchKey in src/lib/text.ts and sqlSearchKey in src/lib/db.ts.
func searchKey(s string) string {
	s = strings.ReplaceAll(trLower.String(s), "ı", "i")
	out, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), s)
	if err != nil {
		out = s
	}
	return strings.TrimSpace(spaceRun.ReplaceAllString(out, " "))
}

// capitalizeWords upper-cases the first letter of every word (Turkish rules: i → İ), leaving the rest as typed.
func capitalizeWords(s string) string {
	s = tidyName(s)
	var b strings.Builder
	startOfWord := true
	for _, r := range s {
		if startOfWord && unicode.IsLetter(r) {
			b.WriteString(trUpper.String(string(r)))
		} else {
			b.WriteRune(r)
		}
		startOfWord = r == ' ' || r == '(' || r == '/' || r == '-' || unicode.IsSpace(r)
	}
	return b.String()
}

func digitsOnly(s string) string { return nonDigits.ReplaceAllString(s, "") }

func runeLen(s string) int { return utf8.RuneCountInString(s) }

// nameError validates a first/last name; returns "" when valid.
func nameError(value, label string) string {
	v := strings.TrimSpace(value)
	switch {
	case runeLen(v) < 2:
		return label + " en az 2 harf olmalı."
	case runeLen(v) > 50:
		return label + " en fazla 50 karakter olabilir."
	case !letterOnly.MatchString(v):
		return label + " yalnızca harf içerebilir."
	}
	return ""
}

// nationalIDError validates a T.C. kimlik numarası (11 digits, checksum rules); returns "" when valid.
func nationalIDError(id string) string {
	if len(id) != 11 {
		return "TC kimlik numarası 11 haneli olmalı."
	}
	if id[0] == '0' {
		return "TC kimlik numarası geçersiz."
	}
	d := make([]int, 11)
	for i, r := range id {
		if r < '0' || r > '9' {
			return "TC kimlik numarası geçersiz."
		}
		d[i] = int(r - '0')
	}
	odd := d[0] + d[2] + d[4] + d[6] + d[8]
	even := d[1] + d[3] + d[5] + d[7]
	tenth := (((odd*7 - even) % 10) + 10) % 10
	if tenth != d[9] {
		return "TC kimlik numarası geçersiz."
	}
	total := 0
	for _, n := range d[:10] {
		total += n
	}
	if total%10 != d[10] {
		return "TC kimlik numarası geçersiz."
	}
	return ""
}

func phoneValid(tel string) bool { return phonePat.MatchString(digitsOnly(tel)) }

func maskNationalID(id string) string {
	if len(id) < 5 {
		return id
	}
	return id[:3] + "******" + id[len(id)-2:]
}

var addressTail = regexp.MustCompile(`(\S+)\s*/\s*(\S+)$`)

// maskAddress shows only the trailing "District / City"; hides everything else.
func maskAddress(address string) string {
	if m := addressTail.FindStringSubmatch(strings.TrimSpace(address)); m != nil {
		return m[1] + " / " + m[2]
	}
	return "••••••"
}

// toInternationalPhone: 05XXXXXXXXX -> +905XXXXXXXXX
func toInternationalPhone(tel string) string {
	d := digitsOnly(tel)
	switch {
	case strings.HasPrefix(d, "90"):
		return "+" + d
	case strings.HasPrefix(d, "0"):
		return "+9" + d
	}
	return "+90" + d
}

// toSingleLine: WhatsApp template parameters cannot contain line breaks or tabs.
func toSingleLine(s string) string { return strings.TrimSpace(spaceRun.ReplaceAllString(s, " ")) }
