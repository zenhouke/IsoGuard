package utils

import "testing"

func TestValidateGroupID(t *testing.T) {
	tests := []struct {
		name    string
		groupID string
		wantErr bool
	}{
		{name: "valid simple", groupID: "default", wantErr: false},
		{name: "valid mixed", groupID: "team_A-01", wantErr: false},
		{name: "empty", groupID: "", wantErr: true},
		{name: "invalid chars", groupID: "team!", wantErr: true},
		{name: "too long", groupID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGroupID(tt.groupID)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error for group_id=%q", tt.groupID)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error for group_id=%q: %v", tt.groupID, err)
			}
		})
	}
}

func TestGroupNetworkID(t *testing.T) {
	if got := GroupNetworkID(""); got != "000000" {
		t.Fatalf("empty group id: got %q, want %q", got, "000000")
	}

	a := GroupNetworkID("group-a")
	b := GroupNetworkID("group-a")
	c := GroupNetworkID("group-b")

	if len(a) != 6 {
		t.Fatalf("network id length: got %d, want 6", len(a))
	}
	if a != b {
		t.Fatalf("network id should be deterministic: %q != %q", a, b)
	}
	if a == c {
		t.Fatalf("different group ids should not produce same suffix in this test: %q == %q", a, c)
	}
}

func TestGroupNetworkIDFromInterface(t *testing.T) {
	if got := GroupNetworkIDFromInterface("wg-abc123", "fallback"); got != "abc123" {
		t.Fatalf("extract suffix failed: got %q, want %q", got, "abc123")
	}

	fallback := GroupNetworkID("fallback")
	if got := GroupNetworkIDFromInterface("wg-", "fallback"); got != fallback {
		t.Fatalf("empty wg suffix should fallback: got %q, want %q", got, fallback)
	}
	if got := GroupNetworkIDFromInterface("eth0", "fallback"); got != fallback {
		t.Fatalf("non-wg interface should fallback: got %q, want %q", got, fallback)
	}
}
