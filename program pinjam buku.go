package main

import "fmt"

func main() {
	var namaBuku string
	var stok, bukuMasuk, bukuKeluar int
	var namaPeminjam string
	var jumlahPinjam int
	var status int
	var transaksi, denda, totalDenda, sen int
	var rataDenda float64
	var minta, kata string
	var nilai int
	var valid bool

	minta = "menu"
	namaBuku = "-"
	namaPeminjam = "-"

	for minta != "keluar" {

		if minta == "menu" {
			fmt.Println("")
			fmt.Println("  +--------------------------------+")
			fmt.Println("  |   SISTEM PINJAM BUKU PERPUS    |")
			fmt.Println("  +--------------------------------+")
			fmt.Println("  |  [1] Buku Masuk                |")
			fmt.Println("  |  [2] Peminjaman                |")
			fmt.Println("  |  [3] Pengembalian              |")
			fmt.Println("  |  [4] Data Buku                 |")
			fmt.Println("  |  [5] Laporan                   |")
			fmt.Println("  |  [0] Keluar                    |")
			fmt.Println("  +--------------------------------+")
		}

		fmt.Print("  Isi ", minta, ": ")
		kata = ""
		fmt.Scan(&kata)
		nilai = -1
		fmt.Sscan(kata, &nilai)
		valid = fmt.Sprint(nilai) == kata && len(kata) <= 4

		if minta == "menu" {
			if kata == "1" && namaBuku == "-" {
				minta = "judul buku"
			} else if kata == "1" {
				minta = "jumlah masuk"
			} else if kata == "2" && jumlahPinjam == 0 && stok > 0 {
				minta = "nama peminjam"
			} else if kata == "3" && jumlahPinjam > 0 {
				minta = "lama pinjam (hari)"
			} else if kata == "4" {
				fmt.Println("  Judul:", namaBuku, "| Stok:", stok, "| Peminjam:", namaPeminjam, "| Dipinjam:", jumlahPinjam)
			} else if kata == "5" {
				fmt.Println("  Buku masuk:", bukuMasuk, "| Keluar:", bukuKeluar, "| Kembali:", bukuKeluar-jumlahPinjam, "| Total denda: Rp", totalDenda)
				if transaksi > 0 {
					rataDenda = float64(totalDenda) / float64(transaksi)
					sen = (totalDenda*200 + transaksi) / (2 * transaksi)
					fmt.Print("  Rata-rata denda: Rp ", sen/100, ",")
					if sen%100 < 10 {
						fmt.Print("0")
					}
					fmt.Println(sen % 100)
					if rataDenda > 0.0 {
						fmt.Println("  Ada pengembalian yang terlambat")
					}
				}
			} else if kata == "0" || kata == "" {
				minta = "keluar"
				fmt.Println("  Terima kasih")
			} else {
				fmt.Println("  >> Menu salah, stok kosong, atau status pinjam tidak sesuai")
			}

		} else if minta == "judul buku" && len(kata) <= 25 {
			namaBuku = kata
			minta = "jumlah masuk"

		} else if minta == "nama peminjam" && len(kata) <= 25 {
			namaPeminjam = kata
			minta = "jumlah pinjam (maks 3)"

		} else if minta == "jumlah masuk" && valid && nilai > 0 {
			stok = stok + nilai
			bukuMasuk = bukuMasuk + nilai
			fmt.Println("  >> Berhasil. Stok:", stok)
			minta = "menu"

		} else if minta == "jumlah pinjam (maks 3)" && valid && nilai > 0 && nilai <= 3 && nilai <= stok {
			jumlahPinjam = nilai
			stok = stok - nilai
			bukuKeluar = bukuKeluar + nilai
			fmt.Println("  >> Berhasil. Batas pinjam 7 hari")
			minta = "menu"

		} else if minta == "lama pinjam (hari)" && valid && nilai > 0 {
			denda = 0
			status = 'T'
			if nilai > 7 {
				denda = (nilai - 7) * 1000 * jumlahPinjam
				status = 'L'
			}
			if status == 'L' {
				fmt.Println("  >> Terlambat", nilai-7, "hari")
			}
			fmt.Println("  >>", namaPeminjam, "mengembalikan buku. Denda: Rp", denda)
			stok = stok + jumlahPinjam
			totalDenda = totalDenda + denda
			transaksi++
			jumlahPinjam = 0
			namaPeminjam = "-"
			minta = "menu"

		} else {
			fmt.Println("  >> Input tidak valid (angka bulat, stok cukup, nama maks 25 huruf)")
		}
	}
}
