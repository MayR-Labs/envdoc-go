package crypto

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	iterations = minIterations
	os.Exit(m.Run())
}

func TestRoundTrip(t *testing.T) {
	for _, plain := range []string{"", "A=1\n", "API_KEY=s3cret\nNAME=\"caf\u00e9\"\n"} {
		enc, err := Encrypt([]byte(plain), "pw")
		if err != nil {
			t.Fatal(err)
		}
		if IsLegacy(enc) {
			t.Fatal("new files must not use the old format")
		}
		got, err := Decrypt(enc, "pw")
		if err != nil || string(got) != plain {
			t.Fatalf("got %q, %v; want %q", got, err, plain)
		}
	}
}

func TestSameInputEncryptsDifferently(t *testing.T) {
	a, _ := Encrypt([]byte("A=1"), "pw")
	b, _ := Encrypt([]byte("A=1"), "pw")
	if a == b {
		t.Fatal("salt and nonce must be random")
	}
}

func TestWrongPassword(t *testing.T) {
	enc, _ := Encrypt([]byte("A=1"), "pw")
	if _, err := Decrypt(enc, "other"); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("got %v, want ErrDecrypt", err)
	}
}

func TestTamperingIsDetected(t *testing.T) {
	enc, _ := Encrypt([]byte("A=1\nB=2\n"), "pw")
	raw, _ := base64.StdEncoding.DecodeString(enc)
	// salt, nonce, ciphertext and tag
	for _, i := range []int{12, 28, headerSize, len(raw) - 1} {
		bad := bytes.Clone(raw)
		bad[i] ^= 1
		if _, err := Decrypt(base64.StdEncoding.EncodeToString(bad), "pw"); !errors.Is(err, ErrDecrypt) {
			t.Errorf("byte %d changed: got %v, want ErrDecrypt", i, err)
		}
	}
}

func TestBadHeaders(t *testing.T) {
	enc, _ := Encrypt([]byte("A=1"), "pw")
	raw, _ := base64.StdEncoding.DecodeString(enc)
	version, low, high := bytes.Clone(raw), bytes.Clone(raw), bytes.Clone(raw)
	version[7] = 9
	copy(low[8:], []byte{0, 0, 0, 1})
	copy(high[8:], []byte{255, 255, 255, 255})
	for name, data := range map[string][]byte{
		"version": version, "few iterations": low, "many iterations": high,
		"truncated": raw[:headerSize+3], "too short": []byte("hello"),
	} {
		if _, err := Decrypt(base64.StdEncoding.EncodeToString(data), "pw"); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if _, err := Decrypt("not base64!", "pw"); err == nil {
		t.Error("expected an error for text that isn't base64")
	}
}

// legacyFile was written by envdoc's code from before v1.1.0
const legacyFile = "KBsCqoHP73+fgs+DjrjaFAJdv0zrvCh+H6erwZXvHx0rPcX2hMR9fpI7bHHiPQLdESf/Vhxgr32UQxwVrvU3KPYSGULodTsnBn8Zkb1NLTA="

func TestOldFilesStillDecrypt(t *testing.T) {
	if !IsLegacy(legacyFile) {
		t.Fatal("old format not recognised")
	}
	got, err := Decrypt(legacyFile, "correct horse")
	if err != nil || string(got) != "API_KEY=old-format\nDEBUG=true\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, err := Decrypt(legacyFile, "wrong"); err == nil {
		t.Fatalf("wrong password gave %q", got)
	}
	// A length that isn't whole blocks used to panic
	raw, _ := base64.StdEncoding.DecodeString(legacyFile)
	if _, err := Decrypt(base64.StdEncoding.EncodeToString(raw[:len(raw)-1]), "correct horse"); err == nil {
		t.Fatal("expected an error for a truncated old file")
	}
}
