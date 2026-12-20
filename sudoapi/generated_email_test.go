package sudoapi

import "testing"

func TestGeneratedEmail(t *testing.T) {
	if got := generatedEmail("elev01", "local.invalid"); got != "email_elev01@local.invalid" {
		t.Fatalf("generatedEmail = %q", got)
	}
}
