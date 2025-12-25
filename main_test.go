package main

import (
	"bullion/tools/filter"
	"testing"
)

func TestValidationDateRange(t *testing.T) {
	tests := []struct {
		Name   string
		Start  string
		End    string
		Result bool
	}{
		{
			Name:   "Gagal - Start dan End sama persis",
			Start:  "2023-10-01T00:00:00+07:00",
			End:    "2023-10-01T00:00:00+07:00",
			Result: false,
		},
		{
			Name:   "Gagal - Start melebihi End",
			Start:  "2023-10-01T11:00:00+07:00",
			End:    "2023-10-01T10:00:00+07:00",
			Result: false,
		},
		{
			Name:   "Berhasil - Rentang waktu valid",
			Start:  "2023-10-01T09:00:00+07:00",
			End:    "2023-10-01T10:00:00+07:00",
			Result: true,
		},
		{
			Name:   "Berhasil - Selisih hanya satu detik",
			Start:  "2023-10-01T10:00:00+07:00",
			End:    "2023-10-01T10:00:01+07:00",
			Result: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			startTime, _ := filter.ParseTime(tt.Start)
			endTime, _ := filter.ParseTime(tt.End)

			hasil, err := filter.ValidationDate(startTime, endTime)

			if tt.Result {
				if err != nil {
					t.Errorf("Ekspektasi sukses tapi dapet error: %v", err)
				}
				if !hasil {
					t.Error("Ekspektasi hasil true tapi dapet false")
				}
			} else {
				if err == nil {
					t.Error("Ekspektasi error tapi malah berhasil")
				}
				if hasil {
					t.Error("Ekspektasi hasil false tapi dapet true")
				}
			}
		})
	}
}

func TestValidationDirectory(t *testing.T) {
	tests := []struct {
		Name   string
		Dir    string
		Result bool
	}{
		{
			Name:   "Directory Tidak ada",
			Dir:    "./folder_yang_pasti_tidak_ada_12345",
			Result: false,
		},
		{
			Name:   "Directory Ada",
			Dir:    "./data",
			Result: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			hasil, err := filter.ValidationDirectory(tt.Dir)

			if tt.Result {
				if err != nil {
					t.Errorf("Ekspektasi sukses tapi dapet error: %v", err)
				}
				if !hasil {
					t.Error("Ekspektasi hasil true tapi dapet false")
				}
			} else {
				if err == nil {
					t.Error("Ekspektasi error tapi malah berhasil")
				}
				if hasil {
					t.Error("Ekspektasi hasil false tapi dapet true")
				}
			}
		})
	}
}
