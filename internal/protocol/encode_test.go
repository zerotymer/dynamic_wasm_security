package protocol

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestVectors(t *testing.T) {
	data, err := os.ReadFile("../../vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct {
		Fields []string
		Order  []int
		Output string `json:"output_hex"`
	}
	if err = json.Unmarshal(data, &vectors); err != nil || len(vectors) < 2 {
		t.Fatalf("bad vectors: %v", err)
	}
	for _, v := range vectors {
		got, err := Encode(v.Fields, v.Order)
		if err != nil || hex.EncodeToString(got) != v.Output {
			t.Errorf("order %v: output mismatch (%v)", v.Order, err)
		}
	}
}

func TestLimits(t *testing.T) {
	fields := make([]string, fieldCount)
	order := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fields[0] = strings.Repeat("가", (maxBytes-44)/3) + "aa"
	if got, err := Encode(fields, order); err != nil || len(got) != maxBytes {
		t.Fatal("boundary rejected")
	}
	fields[0] += "x"
	if _, err := Encode(fields, order); err == nil {
		t.Fatal("oversize accepted")
	}
	fields[0] = "\xff"
	if _, err := Encode(fields, order); err == nil {
		t.Fatal("invalid UTF-8 accepted")
	}
	fields[0] = "a"
	for _, i := range []int{-1, 1, 11} {
		order[0] = i
		if _, err := Encode(fields, order); err == nil {
			t.Fatal("invalid order accepted")
		}
	}
}
