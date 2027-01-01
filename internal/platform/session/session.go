// Package session สร้างและตรวจ session token แบบเซ็นด้วย HMAC-SHA256
// รูปแบบ: base64("<userID>.<วันหมดอายุ unix>") + "." + base64(ลายเซ็น)
// ผู้ใช้อ่าน token ได้ แต่แก้ไขไม่ได้ เพราะไม่มี secret สำหรับเซ็นใหม่
package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const TTL = 7 * 24 * time.Hour

var ErrInvalid = errors.New("invalid session")

type Manager struct{ secret []byte }

func New(secret string) *Manager {
	return &Manager{secret: []byte(secret)}
}

func (m *Manager) Create(userID uint) string {
	return m.create(userID, time.Now().Add(TTL))
}

func (m *Manager) create(userID uint, expires time.Time) string {
	payload := encode([]byte(fmt.Sprintf("%d.%d", userID, expires.Unix())))
	return payload + "." + encode(m.sign(payload))
}

func (m *Manager) Verify(token string) (uint, error) {
	payload, sig, ok := strings.Cut(token, ".")
	if !ok {
		return 0, ErrInvalid
	}

	// ตรวจลายเซ็นก่อนอ่านข้อมูลข้างในเสมอ และใช้ hmac.Equal กัน timing attack
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, m.sign(payload)) {
		return 0, ErrInvalid
	}

	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return 0, ErrInvalid
	}
	idText, expText, _ := strings.Cut(string(raw), ".")
	id, err := strconv.ParseUint(idText, 10, 64)
	if err != nil || id == 0 {
		return 0, ErrInvalid
	}
	exp, err := strconv.ParseInt(expText, 10, 64)
	if err != nil || time.Now().Unix() >= exp {
		return 0, ErrInvalid
	}
	return uint(id), nil
}

func (m *Manager) sign(payload string) []byte {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
