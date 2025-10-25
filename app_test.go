package main

import (
	"testing"
)

func TestExtractFileData(t *testing.T) {
	const expected_eff float32 = 16.48
	const expected_ff float32 = 74.6
	const expected_voc float32 = 1021.5
	const expected_jsc float32 = 21.64

	data, err := extractFileData("testdata/jv_data.asc")
	if err != nil {
		t.Errorf("%q", err)
	}
	if data.eff != expected_eff {
		t.Errorf("eff")
	}
	if data.ff != expected_ff {
		t.Errorf("ff")
	}
	if data.voc != expected_voc {
		t.Errorf("voc")
	}
	if data.jsc != expected_jsc {
		t.Errorf("jsc")
	}
}
