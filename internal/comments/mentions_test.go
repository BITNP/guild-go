package comments

import (
	"strings"
	"testing"
)

func TestNormalizeMentions(t *testing.T) {
	const body = "  🙂 @猫和 @狗  "
	for _, input := range [][]Mention{
		{{Subject: "cat", Start: -1, End: 4}},
		{{Subject: "cat", Start: 4, End: 5}},
		{{Subject: "cat", Start: 3, End: 6}},
		{{Subject: "cat", Start: 4, End: 10}, {Subject: "dog", Start: 8, End: 10}},
		{{Subject: " cat ", Start: 4, End: 6}},
		{{Subject: "cat", Start: 4, End: 12}},
	} {
		if result, err := normalizeMentions(body, strings.TrimSpace(body), input); err == nil {
			t.Errorf("accepted %+v: %+v", input, result)
		}
	}
	input := []Mention{{Subject: "dog", Start: 8, End: 10}, {Subject: "cat", Start: 4, End: 6}}
	out, err := normalizeMentions(body, strings.TrimSpace(body), input)
	if err != nil || len(out) != 2 || out[0] != (Mention{Subject: "cat", Start: 2, End: 4}) ||
		out[1] != (Mention{Subject: "dog", Start: 6, End: 8}) {
		t.Fatalf("normalized mentions = %+v, %v", out, err)
	}
}
