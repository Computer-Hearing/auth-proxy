package password

import "testing"

func TestHashVerify(t *testing.T) {
	params := DefaultParams()
	params.Memory = 8 * 1024
	params.Iterations = 1
	params.Threads = 1

	hash, err := Hash("correct horse battery staple", params)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if hash == "" {
		t.Fatal("Hash returned empty string")
	}

	ok, err := Verify("correct horse battery staple", hash)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !ok {
		t.Fatal("Verify returned false for correct password")
	}

	ok, err = Verify("wrong password", hash)
	if err != nil {
		t.Fatalf("Verify wrong: %v", err)
	}
	if ok {
		t.Fatal("Verify returned true for wrong password")
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	for _, encoded := range []string{"", "plain", "$argon2i$v=19$m=1,t=1,p=1$a$b", "$argon2id$v=19$m=x,t=1,p=1$a$b"} {
		if _, err := Verify("x", encoded); err == nil {
			t.Fatalf("Verify(%q) expected error", encoded)
		}
	}
}

func TestRandom(t *testing.T) {
	a, err := Random(16)
	if err != nil {
		t.Fatalf("Random: %v", err)
	}
	b, err := Random(16)
	if err != nil {
		t.Fatalf("Random: %v", err)
	}
	if len(a) < 16 {
		t.Fatalf("Random returned %d chars", len(a))
	}
	if a == b {
		t.Fatal("Random returned duplicate values")
	}
}
