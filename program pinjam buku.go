package main

import "fmt"

func main() {
	var namaBuku, namaPeminjam, pilih, enter string
	var stok, bukuMasuk, bukuKeluar, peminjaman, pengembalian, totalDenda int
	for pilih != "0" {
		fmt.Println("\n  +--------------------------------+")
		fmt.Println("  |   SISTEM PINJAM BUKU PERPUS    |")
		fmt.Println("  +--------------------------------+")
		fmt.Println("  |  [1] Buku Masuk                |")
		fmt.Println("  |  [2] Peminjaman                |")
		fmt.Println("  |  [3] Pengembalian              |")
		fmt.Println("  |  [4] Data Buku                 |")
		fmt.Println("  |  [5] Cek Keterlambatan         |")
		fmt.Println("  |  [6] Laporan                   |")
		fmt.Println("  |  [0] Keluar                    |")
		fmt.Println("  +--------------------------------+")
		fmt.Print("  Pilih menu: ")
		pilih = ""
		fmt.Scanln(&pilih)
		if pilih == "1" {
			var a, b, c, d, e string
			var jumlah int
			fmt.Print("  Nama buku: ")
			fmt.Scanln(&a, &b, &c, &d, &e)
			fmt.Print("  Jumlah masuk: ")
			fmt.Scanln(&jumlah)
			if a != "" && jumlah > 0 {
				namaBuku = a + " " + b + " " + c + " " + d + " " + e
				stok = stok + jumlah
				bukuMasuk = bukuMasuk + jumlah
				fmt.Println("  >> Berhasil. Stok:", stok)
			} else {
				fmt.Println("  >> Input tidak valid")
			}
		} else if pilih == "2" && peminjaman == 0 {
			var a, b, c, d, e string
			fmt.Print("  Nama peminjam: ")
			fmt.Scanln(&a, &b, &c, &d, &e)
			fmt.Print("  Jumlah buku: ")
			fmt.Scanln(&peminjaman)
			if a != "" && peminjaman > 0 && peminjaman <= stok {
				namaPeminjam = a + " " + b + " " + c + " " + d + " " + e
				stok = stok - peminjaman
				bukuKeluar = bukuKeluar + peminjaman
				fmt.Println("  >> Berhasil. Batas pinjam 7 hari")
			} else {
				peminjaman = 0
				fmt.Println("  >> Input tidak valid / stok kurang")
			}
		} else if (pilih == "3" || pilih == "5") && peminjaman > 0 {
			var lama, denda int
			fmt.Print("  Lama pinjam (hari): ")
			fmt.Scanln(&lama)
			if lama > 7 {
				denda = (lama - 7) * 1000 * peminjaman
			}
			fmt.Println("  Peminjam:", namaPeminjam)
			fmt.Println("  Denda: Rp", denda)
			if pilih == "3" && lama > 0 {
				stok = stok + peminjaman
				pengembalian = pengembalian + peminjaman
				totalDenda = totalDenda + denda
				peminjaman = 0
				fmt.Println("  >> Buku sudah dikembalikan")
			}
		} else if pilih == "4" {
			fmt.Println("  Nama buku:", namaBuku)
			fmt.Println("  Stok:", stok)
			fmt.Println("  Sedang dipinjam:", peminjaman)
		} else if pilih == "6" {
			fmt.Println("  Buku masuk:", bukuMasuk)
			fmt.Println("  Buku keluar:", bukuKeluar)
			fmt.Println("  Pengembalian:", pengembalian)
			fmt.Println("  Total denda: Rp", totalDenda)
		} else if pilih != "0" {
			fmt.Println("  >> Pilihan salah / belum bisa dipakai")
		}
		if pilih != "0" {
			fmt.Print("  Tekan Enter...")
			fmt.Scanln(&enter)
		}
	}
}
