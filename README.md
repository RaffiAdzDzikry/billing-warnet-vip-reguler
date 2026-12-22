# Billing Warnet VIP dan Reguler (hitungBiayaPC)

Program CLI (command-line interface) berbasis Bahasa Go untuk menghitung total biaya penyewaan komputer (PC) warnet berdasarkan jenis layanan dan durasi pemakaian.

## Deskripsi
Aplikasi ini menyediakan dua kategori PC dengan tarif per jam berbeda:
- **Reguler** (kode tier `R`) — Rp5.500/jam
- **VIP** (kode tier `V`) — Rp8.500/jam

Program melakukan validasi input untuk:
- Jenis PC (hanya menerima `reguler`/`REGULER` atau `vip`/`VIP`)
- Durasi sewa (harus lebih dari 0 jam)
- Konfirmasi ulang perhitungan (`y`/`Y` atau `n`/`N`)

Hasil perhitungan ditampilkan dalam bentuk slip billing terformat.

## Cara Menjalankan
Pastikan Go sudah terinstall, lalu jalankan:

```bash
go run main.go
```

## Anggota Kelompok
- Raffi Adz Dzikry
- Magasa Dhariel Satria Nararya

## Mata Kuliah
Berpikir Komputasional dan Pengenalan Pemrograman — Prodi S1 Teknologi Informasi, TA 2026/2027 Semester Ganjil

## Mata Kuliah
Berpikir Komputasional dan Pengenalan Pemrograman — Prodi S1 Teknologi Informasi, TA 2026/2027 Semester Ganjil
