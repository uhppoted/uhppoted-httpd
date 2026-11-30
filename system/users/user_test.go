package users

import (
	"encoding/json"
	"reflect"
	"testing"

	"codeberg.org/uhppoted/uhppoted-httpd/types"
)

func TestUserJSONMarshal(t *testing.T) {
	u := User{
		OID:      "0.8.2",
		name:     "Minimal Driver",
		uid:      "user135",
		role:     "user",
		salt:     []byte{0x34, 0xcc, 0xa1, 0x76, 0x28, 0xa3, 0x08, 0x99, 0x54, 0xc4, 0xeb, 0xc7, 0xb7, 0x1a, 0xb9, 0x2f},
		password: "e8f69c9cbb6894ce282b3da0a3be41d82e21639f68a0a99507f7ad17243a62a9",
		otp:      "d3ee92ab53380af399d2b235fe5ad3784092c5e825da2f04f67ee9038fc1d3e3",
		locked:   true,
		created:  types.MustParseTimestamp("2022-02-10 18:42:48 UTC"),
		modified: types.MustParseTimestamp("2026-11-26 17:19:34 UTC"),
	}

	expected := `{
  "OID": "0.8.2",
  "name": "Minimal Driver",
  "uid": "user135",
  "role": "user",
  "salt": "34cca17628a3089954c4ebc7b71ab92f",
  "password": "e8f69c9cbb6894ce282b3da0a3be41d82e21639f68a0a99507f7ad17243a62a9",
  "otp": "d3ee92ab53380af399d2b235fe5ad3784092c5e825da2f04f67ee9038fc1d3e3",
  "locked": true,
  "created": "2022-02-10 18:42:48 UTC",
  "modified": "2026-11-26 17:19:34 UTC"
}`

	if bytes, err := json.MarshalIndent(u, "", "  "); err != nil {
		t.Fatalf("%v", err)
	} else if string(bytes) != expected {
		t.Errorf("invalid user JSON\n   expected:%v\n,    got:     %v\n", expected, string(bytes))
	}
}

func TestUserJSONUnmarshal(t *testing.T) {
	JSON := `{
		"OID": "0.8.2",
        "name": "Minimal Driver",
        "uid": "user135",
        "role": "user",
        "salt": "34cca17628a3089954c4ebc7b71ab92f",
        "password": "e8f69c9cbb6894ce282b3da0a3be41d82e21639f68a0a99507f7ad17243a62a9",
        "otp": "d3ee92ab53380af399d2b235fe5ad3784092c5e825da2f04f67ee9038fc1d3e3",
        "locked": true,
        "created": "2022-02-10 18:42:48 UTC",
        "modified": "2026-11-26 17:19:34 UTC"
    }`

	expected := User{
		OID:      "0.8.2",
		name:     "Minimal Driver",
		uid:      "user135",
		role:     "user",
		salt:     []byte{0x34, 0xcc, 0xa1, 0x76, 0x28, 0xa3, 0x08, 0x99, 0x54, 0xc4, 0xeb, 0xc7, 0xb7, 0x1a, 0xb9, 0x2f},
		password: "e8f69c9cbb6894ce282b3da0a3be41d82e21639f68a0a99507f7ad17243a62a9",
		otp:      "d3ee92ab53380af399d2b235fe5ad3784092c5e825da2f04f67ee9038fc1d3e3",
		locked:   true,
		created:  types.MustParseTimestamp("2022-02-10 18:42:48 UTC"),
		modified: types.MustParseTimestamp("2026-11-26 17:19:34 UTC"),
	}

	var u User
	if err := json.Unmarshal([]byte(JSON), &u); err != nil {
		t.Fatalf("%v", err)
	} else if !reflect.DeepEqual(u, expected) {
		t.Errorf("invalid unmarshalled user\n   expected:%v\n,    got:     %v\n", expected, u)
	}
}

func TestUserJSONUnmarshalWithMissingLocked(t *testing.T) {
	JSON := `{
		"OID": "0.8.2",
        "name": "Minimal Driver",
        "uid": "user135",
        "role": "user",
        "salt": "34cca17628a3089954c4ebc7b71ab92f",
        "password": "e8f69c9cbb6894ce282b3da0a3be41d82e21639f68a0a99507f7ad17243a62a9",
        "otp": "d3ee92ab53380af399d2b235fe5ad3784092c5e825da2f04f67ee9038fc1d3e3",
        "created": "2022-02-10 18:42:48 UTC",
        "modified": "2026-11-26 17:19:34 UTC"
    }`

	expected := User{
		OID:      "0.8.2",
		name:     "Minimal Driver",
		uid:      "user135",
		role:     "user",
		salt:     []byte{0x34, 0xcc, 0xa1, 0x76, 0x28, 0xa3, 0x08, 0x99, 0x54, 0xc4, 0xeb, 0xc7, 0xb7, 0x1a, 0xb9, 0x2f},
		password: "e8f69c9cbb6894ce282b3da0a3be41d82e21639f68a0a99507f7ad17243a62a9",
		otp:      "d3ee92ab53380af399d2b235fe5ad3784092c5e825da2f04f67ee9038fc1d3e3",
		locked:   false,
		created:  types.MustParseTimestamp("2022-02-10 18:42:48 UTC"),
		modified: types.MustParseTimestamp("2026-11-26 17:19:34 UTC"),
	}

	var u User
	if err := json.Unmarshal([]byte(JSON), &u); err != nil {
		t.Fatalf("%v", err)
	} else if !reflect.DeepEqual(u, expected) {
		t.Errorf("invalid unmarshalled user\n   expected:%v\n,    got:     %v\n", expected, u)
	}
}
