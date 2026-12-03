# persis-times-go

Library hisab **PERSIS TIMES** untuk Go: waktu salat, arah kiblat, kalender Hijriah (MABIMS / Wujudul Hilal /
Ummul Qura / Turki-KHGT), hisab awal bulan, visibilitas hilal, serta gerhana Bulan dan Matahari. Posisi Matahari
**VSOP87D** dan Bulan **ELPMPP02**.

Port 1:1 dari package Dart [`persis_times`](https://pub.dev/packages/persis_times) (mesin hisab aplikasi PERSIS TIMES,
Dewan Hisab dan Rukyat PP Persatuan Islam), diuji paritas terhadap fixture
[persis-times-fixtures](https://github.com/PersisLabs/persis-times-fixtures).

> **Status: sedang diport** (lihat [issue #1](https://github.com/PersisLabs/persis-times-go/issues/1)).

Port lain:

- JavaScript/TypeScript [`@persislabs/persis-times`](https://github.com/PersisLabs/falak-libs/tree/main/packages/persis-times)
- PHP [`persislabs/persis-times`](https://github.com/PersisLabs/persis-times-php)
- Java/Kotlin [`io.github.persislabs:persis-times`](https://github.com/PersisLabs/persis-times-java)

## Pengembangan

```bash
go run ./scripts/fetch-fixtures   # unduh fixture paritas (versi + sha256 dipin)
go test ./...
```

Butuh **Go 1.26** atau lebih baru. Panduan port: [PORTING.md](PORTING.md).

## Lisensi

MIT
