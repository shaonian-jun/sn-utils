package validatorx

import (
	"reflect"
	"regexp"
	"testing"
)

func TestRegexpConstantsAreValid(t *testing.T) {
	// 原 MAIL_REG 使用 \A / \z，Go RE2 不支持，MustCompile 会 panic。
	for name, pattern := range map[string]string{
		"NUM_REG": NUM_REG, "MAIL_REG": MAIL_REG, "FLOAT_REG": FLOAT_REG, "URL_REG": URL_REG,
	} {
		if _, err := regexp.Compile(pattern); err != nil {
			t.Errorf("%s invalid: %v", name, err)
		}
	}
	if !regexp.MustCompile(NUM_REG).MatchString("123") {
		t.Fatal("NUM_REG should match digits")
	}
	if regexp.MustCompile(FLOAT_REG).MatchString("1x2") {
		t.Fatal("FLOAT_REG must not treat '.' as a wildcard")
	}
}

func TestPortValidatorBoundary(t *testing.T) {
	v := &PortValidator{}
	params := map[string]interface{}{"name": "port"}
	ok, _ := v.Validate(params, reflect.ValueOf("65535"))
	if !ok {
		t.Fatal("65535 should be valid")
	}
	ok, _ = v.Validate(params, reflect.ValueOf("65536"))
	if ok {
		t.Fatal("65536 should be rejected")
	}
}

func TestArrayValidatorPropagatesRangeError(t *testing.T) {
	v := &ArrayValidator{Range: Range{Min: "1", Max: "2"}}
	params := map[string]interface{}{"name": "arr"}
	// 3 个参数属于非法 range；原实现丢弃该错误后仍可能判定通过。
	ok, err := v.Validate(params, reflect.ValueOf([]string{"a"}), "1", "2", "3")
	if ok || err == nil {
		t.Fatalf("ok=%v err=%v, want ok=false with error", ok, err)
	}
}

func TestNewValidatorInstancesAreIsolated(t *testing.T) {
	a, b := New(), New()
	a.SetValidator("custom", &RequiredValidator{})
	if _, exists := b.validator["custom"]; exists {
		t.Fatal("SetValidator leaked into another instance via shared global map")
	}
}

func TestValidateNilInputDoesNotPanic(t *testing.T) {
	v := New()
	if errs := v.Validate(nil); len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if err := v.LazyValidate(nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
