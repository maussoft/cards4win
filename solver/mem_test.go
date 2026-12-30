package main

import "testing"

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{
		"16GiB": 16 << 30, "16g": 16 << 30, "8000MB": 8e9, "512M": 512 << 20, "1.5GiB": 3 << 29, "100000000": 1e8,
	} {
		if got, err := parseSize(in); err != nil || got != want {
			t.Errorf("parseSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "lots", "-1G", "1K", "GiB"} {
		if _, err := parseSize(in); err == nil {
			t.Errorf("parseSize(%q) is read as a size", in)
		}
	}
}

func TestMemoryLimit(t *testing.T) {
	t.Setenv("GOMEMLIMIT", "")
	if got, err := memoryLimit("off", true); err != nil || got != 0 {
		t.Errorf("off: %d, %v", got, err)
	}
	if _, err := memoryLimit("150%", true); err == nil {
		t.Error("150% is read as a share")
	}
	if total, err := totalMemory(); err == nil {
		if got, err := memoryLimit("50%", false); err != nil || got != total/2 {
			t.Errorf("50%% of %d: %d, %v", total, got, err)
		}
	}
	t.Setenv("GOMEMLIMIT", "8GiB")
	if got, err := memoryLimit("50%", false); err != nil || got != 0 {
		t.Errorf("the default with GOMEMLIMIT: %d, %v; want 0 (GOMEMLIMIT stays)", got, err)
	}
	if got, err := memoryLimit("4GiB", true); err != nil || got != 4<<30 {
		t.Errorf("-mem 4GiB with GOMEMLIMIT: %d, %v", got, err)
	}
}
