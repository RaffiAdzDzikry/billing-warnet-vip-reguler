# Billing Warnet VIP dan Reguler (`hitungBiayaPC`)

Aplikasi berbasis *command-line interface* (CLI) yang ditulis menggunakan bahasa Go untuk menghitung total biaya penyewaan komputer (PC) warnet berdasarkan kategori layanan dan durasi penggunaan. Repositori ini disusun untuk memenuhi tugas BKPP Kelompok 10 (kelas `BS1IT-50-REG-03`).

## Tarif Layanan
Program menyediakan dua kategori PC dengan tarif per jam sebagai berikut:

- **Reguler** (kode `R`): Rp5.500/jam
- **VIP** (kode `V`): Rp8.500/jam

## Validasi Masukan
Untuk menjaga keakuratan perhitungan, program menerapkan validasi masukan pada beberapa tahap:

- **Jenis PC**: hanya menerima nilai `reguler`/`REGULER` atau `vip`/`VIP`.
- **Durasi sewa**: harus bernilai lebih besar dari `0` jam.
- **Konfirmasi perhitungan ulang**: menerima pilihan `y`/`Y` untuk mengulang proses atau `n`/`N` untuk mengakhiri program.

## Cara Menjalankan
1. Pastikan Go telah terpasang pada sistem.
2. Masuk ke direktori repositori proyek.
3. Jalankan berkas utama melalui terminal:
   ```bash
   go run main.go
