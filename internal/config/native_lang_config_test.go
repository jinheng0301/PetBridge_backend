package config

import (
	"strings"
	"testing"
)

func TestLoad_NativeLangChangeDays(t *testing.T) {
	c, err := Load(env(required()))
	if err != nil {
		t.Fatal(err)
	}
	if c.NativeLangChangeDays != 30 {
		t.Fatalf("default = %d, want 30", c.NativeLangChangeDays)
	}
	c, err = Load(env(with(required(), "NATIVE_LANG_CHANGE_DAYS", "0")))
	if err != nil || c.NativeLangChangeDays != 0 {
		t.Fatalf("local 0: %+v %v", c, err)
	}
	for _, e := range []map[string]string{
		with(required(), "NATIVE_LANG_CHANGE_DAYS", "-1"),
		with(required(), "NATIVE_LANG_CHANGE_DAYS", "x"),
		with(staging(), "NATIVE_LANG_CHANGE_DAYS", "0"),
	} {
		if p := problems(t, errOf(Load(env(e)))); !strings.Contains(p, "NATIVE_LANG_CHANGE_DAYS") {
			t.Errorf("%v: %s", e, p)
		}
	}
}
