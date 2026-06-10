package util

import (
	"encoding/json"
	"os"
	"strings"
	"time"
)

// MarshalToJSON marshals data to JSON []byte, returns error if failed
func MarshalToJSON(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

// NowUTC returns current time in UTC
func NowUTC() time.Time {
	return time.Now().UTC()
}

// CreateDirectory create multiple directory.
func CreateDirectory(paths ...string) (err error) {
	for _, path := range paths {
		_, notExistError := os.Stat(path)
		if os.IsNotExist(notExistError) {
			if err = os.MkdirAll(path, os.ModePerm); err != nil {
				return err
			}
		}
	}
	return
}

// ExtractPhoneNumber extracts the phone number from a WhatsApp JID string like "6287850010020@s.whatsapp.net".
func ExtractPhoneNumber(jid string) string {
	parts := strings.Split(jid, "@")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// NormalizeIndonesianNumber converts a phone number starting with "0" (e.g., "08xx")
// to the Indonesian international format "62xx". If the number already starts with
// "62" or is not an Indonesian number, it is returned unchanged.
func NormalizeIndonesianNumber(phone string) string {
	// Strip any leading '+' if present
	phone = strings.TrimPrefix(phone, "+")
	// If it starts with "0", replace the leading "0" with "62"
	if strings.HasPrefix(phone, "0") && len(phone) > 1 {
		return "62" + phone[1:]
	}
	return phone
}

// EnsureWhatsAppJID checks if the input string contains '@s.whatsapp.net'.
// If not, it normalizes the Indonesian prefix ("08xx" → "628xx") and appends
// the suffix.
func EnsureWhatsAppJID(jid string) string {
	if !strings.HasSuffix(jid, "@s.whatsapp.net") {
		return NormalizeIndonesianNumber(jid) + "@s.whatsapp.net"
	}
	return jid
}
