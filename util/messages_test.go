package util

import "testing"

func TestNormalizeLangAndInitLogLang(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "", want: "vi"},
		{input: "vi", want: "vi"},
		{input: "vi-VN", want: "vi"},
		{input: "en", want: "en"},
		{input: "en-US", want: "en"},
		{input: "zh", want: "zh"},
		{input: "zh-cn", want: "zh"},
		{input: "unknown", want: "vi"},
	}

	for _, tt := range tests {
		if got := NormalizeLang(tt.input); got != tt.want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", tt.input, got, tt.want)
		}
		if got := InitLogLang(tt.input); got != tt.want {
			t.Errorf("InitLogLang(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}

	InitLogLang("vi")
	if got := LogStr("监听 %s", ":9876"); got != "Đang lắng nghe tại :9876" {
		t.Errorf("Vietnamese LogStr = %q", got)
	}
	if got := Ordinal(2, "vi"); got != "2" {
		t.Errorf("Ordinal(2, vi) = %q, want 2", got)
	}
}
