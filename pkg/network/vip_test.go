package network

import (
	"strings"
	"testing"
)

func TestValidateVIPWithMasters(t *testing.T) {
	if err := ValidateVIPWithMasters("vip", "10.161.42.3", []string{"10.161.42.29", "10.161.42.175"}); err != nil {
		t.Fatal(err)
	}
	err := ValidateVIPWithMasters("vip", "10.161.42.3", []string{"10.161.42.29", "10.161.40.172"})
	if err == nil || !strings.Contains(err.Error(), "10.161.40.172") || !strings.Contains(err.Error(), "/24") {
		t.Fatalf("error = %v", err)
	}
	if err := ValidateVIPWithMasters("vip", "", []string{"10.161.40.172"}); err != nil {
		t.Fatalf("empty VIP error = %v", err)
	}
}
