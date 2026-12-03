// Package data menyimpan tabel koefisien VSOP87D & ELPMPP02 dalam format biner PTD1 (dihasilkan
// scripts/ConvertData.java di port Java dari package Dart persis_times 1.0.47).
//
// Format (big-endian, sama dengan java.io.DataOutputStream):
//
//	"PTD1" | int32 jumlahTabel | per tabel: uint16 panjangNama, nama (ASCII), int32 jumlahBaris,
//	per baris: int32 jumlahKolom, float64 × jumlahKolom
package data

import "embed"

// FS berisi file <Nama>.bin, mis. MoonDataL101.bin.
//
//go:embed *.bin
var FS embed.FS
