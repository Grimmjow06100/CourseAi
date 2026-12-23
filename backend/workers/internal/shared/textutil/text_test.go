package textutil

import (
	"reflect"
	"testing"
)

func TestTextNormalization(t *testing.T) {
	if got := CollapseWhitespace("  formation\n Linux\t avancee "); got != "formation Linux avancee" {
		t.Fatalf("unexpected collapsed text: %q", got)
	}
	want := []string{"one", "two words"}
	if got := NormalizeNonBlank([]string{" one ", " ", "two\twords"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected normalized values: %#v", got)
	}
}

func TestUniqueAndContainsIgnoreWhitespace(t *testing.T) {
	if got := Unique([]string{" one", "one ", "", "two\twords"}); !reflect.DeepEqual(got, []string{"one", "two words"}) {
		t.Fatalf("unexpected unique values: %#v", got)
	}
	if !Contains([]string{"two  words"}, " two words") || Contains([]string{"one"}, "two") {
		t.Fatal("Contains must compare normalized values")
	}
}

func TestOptionalTextHelpers(t *testing.T) {
	if TrimmedPointer("  ") != nil || TrimmedPointerFrom(nil) != nil {
		t.Fatal("blank and nil optional strings must remain nil")
	}
	value := " value "
	if got := TrimmedPointerFrom(&value); got == nil || *got != "value" {
		t.Fatalf("unexpected optional value: %v", got)
	}
}
