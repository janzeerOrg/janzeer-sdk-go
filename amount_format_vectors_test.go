package janzeer_test

import (
	"encoding/json"
	"testing"

	janzeer "github.com/janzeerorg/janzeer-sdk-go"
	"github.com/janzeerorg/janzeer-sdk-go/internal/vectors"
)

// The shared conformance vectors: every SDK prints exactly these strings.
func TestAmountFormatVectors(t *testing.T) {
	var v struct {
		Format []struct {
			Amount   string `json:"amount"`
			Decimals *int   `json:"decimals"`
			Trim     *bool  `json:"trim"`
			Ticker   *bool  `json:"ticker"`
			Group    bool   `json:"group"`
			Expected string `json:"expected"`
		} `json:"format"`
		RejectedAmounts []string `json:"rejectedAmounts"`
		Parse           []struct {
			Input    string `json:"input"`
			Expected string `json:"expected"`
		} `json:"parse"`
	}
	if err := json.Unmarshal(vectors.AmountFormat, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Format) == 0 || len(v.RejectedAmounts) == 0 || len(v.Parse) == 0 {
		t.Fatal("empty vectors")
	}
	for _, c := range v.Format {
		o := janzeer.FormatOptions{Group: c.Group}
		if c.Decimals != nil {
			o.Decimals = *c.Decimals
			if o.Decimals == 0 {
				o.Decimals = janzeer.NoDecimals // in Go the zero value means the default
			}
		}
		o.KeepZeros = c.Trim != nil && !*c.Trim
		o.NoTicker = c.Ticker != nil && !*c.Ticker
		got, err := janzeer.FormatJNZ(c.Amount, o)
		if err != nil || got != c.Expected {
			t.Errorf("FormatJNZ(%q, %+v) = %q (%v), want %q", c.Amount, o, got, err, c.Expected)
		}
	}
	for _, a := range v.RejectedAmounts {
		if got, err := janzeer.FormatJNZ(a, janzeer.FormatOptions{}); err == nil {
			t.Errorf("FormatJNZ(%q) = %q, want an error", a, got)
		}
	}
	// rejectedDecimals is not tested here: a negative Decimals means "none" in Go (NoDecimals), by design.
	for _, c := range v.Parse {
		got, err := janzeer.ParseJNZ(c.Input)
		if err != nil || got != c.Expected {
			t.Errorf("ParseJNZ(%q) = %q (%v), want %q", c.Input, got, err, c.Expected)
		}
	}
}
