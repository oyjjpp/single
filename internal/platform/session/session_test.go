package session

import "testing"

func TestDecodeLegacyAndJSON(t *testing.T) {
	legacy := Decode("refresh-token-value")
	if legacy.RefreshToken != "refresh-token-value" {
		t.Fatalf("legacy token = %s", legacy.RefreshToken)
	}

	payload, err := Encode(Record{RefreshToken: "abc", Username: "admin", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	got := Decode(payload)
	if got.RefreshToken != "abc" || got.Username != "admin" || got.IP != "127.0.0.1" {
		t.Fatalf("decoded = %+v", got)
	}
}

func TestParseSessionKey(t *testing.T) {
	userID, sessionID, ok := parseSessionKey(1, "admin:session:1:9:abcd")
	if !ok || userID != 9 || sessionID != "abcd" {
		t.Fatalf("got %d %s %v", userID, sessionID, ok)
	}
}
