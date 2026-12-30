# Program Perhitungan Biaya Sewa PC Warnet Reguler dan VIP

Program berbasis terminal (Bahasa Go) untuk menghitung biaya sewa PC warnet dan menampilkan slip billing.

## Tarif

- Reguler (kode R): Rp5.500 per jam
- VIP (kode V): Rp8.500 per jam

## Fitur

- Validasi jenis PC: `reguler`, `REGULER`, `vip`, atau `VIP`
- Validasi durasi: bilangan bulat 1 sampai 24 jam
- Slip billing
- Bisa menghitung ulang (`y`) atau keluar (`n`)

## Cara Menjalankan

```bash
go run hitungBiayaPC.go
```

## Contoh

```
Masukkan jenis PC (reguler/vip): vip
Masukkan durasi (jam, 1-24): 3
...
TOTAL BIAYA    : Rp 25500
```

## Anggota Kelompok 10

- Raffi Adz Dzikry (103032600102)
- Magasa Dhariel Satria Nararya (103032600082)

Kelas BS1IT-50-REG-03, Telkom University
