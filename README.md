# Billing Warnet VIP dan Reguler

Program berbasis teks dalam bahasa Go untuk menghitung biaya sewa PC di warnet. Dibuat untuk Tugas Proyek mata kuliah Berpikir Komputasional dan Pengenalan Pemrograman, S1 Teknologi Informasi, Telkom University.

## Anggota

- Raffi Adz Dzikry (103032600102)
- Magasa Dhariel Satria Nararya (103032600082)
- Kelas BS1IT-50-REG-03

## Tarif

- Reguler (kode R): Rp5.500 per jam
- VIP (kode V): Rp8.500 per jam

## Fitur

- Menghitung total biaya dan mencetak slip billing.
- Jenis PC hanya menerima `reguler`, `REGULER`, `vip`, atau `VIP`.
- Durasi harus bilangan bulat lebih dari 0.
- Bisa menghitung transaksi berikutnya tanpa menjalankan ulang program.

## Cara Menjalankan

```bash
go run main.go
```

## Contoh

```
Masukkan jenis PC (reguler/vip): vip
Masukkan durasi (jam, minimal 1): 3
==========================================
             SLIP BILLING WARNET          
==========================================
Kode Tier      : V
Jenis PC       : vip
Status VIP     : true
------------------------------------------
Tarif / Jam    : Rp 8500
Durasi         : 3 jam
------------------------------------------
TOTAL BIAYA    : Rp 25500
==========================================

Hitung lagi? (y/n): n
Program selesai
```
