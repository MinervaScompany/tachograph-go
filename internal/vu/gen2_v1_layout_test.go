package vu

import (
	"bytes"
	"testing"
)

func recordArray(recordType byte, recordSize, noOfRecords int) []byte {
	b := []byte{recordType, byte(recordSize >> 8), byte(recordSize), byte(noOfRecords >> 8), byte(noOfRecords)}
	return append(b, bytes.Repeat([]byte{0xAA}, recordSize*noOfRecords)...)
}

func TestParseVehicleRegistrationIdentificationRecordArray_14Bytes(t *testing.T) {
	data := append([]byte{0x24, 0x00, 0x0E, 0x00, 0x01, 0x01}, []byte("TEST123      ")...)
	vrn, size, err := parseVehicleRegistrationIdentificationRecordArray(data, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if size != len(data) {
		t.Errorf("size = %d, want %d", size, len(data))
	}
	if vrn.GetNumber() == nil {
		t.Error("number not set")
	}
}

func TestSizeUntilSignatureRecordArray(t *testing.T) {
	var data []byte
	data = append(data, recordArray(0x19, 2, 1)...)
	data = append(data, recordArray(recordTypeCalibration, 3, 2)...)
	data = append(data, recordArray(recordTypeSignature, 64, 1)...)
	want := len(data)
	data = append(data, 0x76, 0x25) // next transfer

	total, sig, ok := sizeUntilSignatureRecordArray(data)
	if !ok || total != want || sig != 5+64 {
		t.Errorf("got (%d, %d, %v), want (%d, %d, true)", total, sig, ok, want, 5+64)
	}

	if _, _, ok := sizeUntilSignatureRecordArray(recordArray(0x19, 2, 1)); ok {
		t.Error("ok = true without a SignatureRecordArray")
	}
}

func TestSizeOfCertificateRecordArrays(t *testing.T) {
	data := append(recordArray(0x0B, 10, 1), recordArray(0x0B, 12, 1)...)
	want := len(data)
	data = append(data, 0x01, 0x02)

	got, err := sizeOfCertificateRecordArrays(data)
	if err != nil || got != want {
		t.Errorf("got (%d, %v), want (%d, nil)", got, err, want)
	}
	if _, err := sizeOfCertificateRecordArrays(data[:8]); err == nil {
		t.Error("expected error on truncated data")
	}
}
