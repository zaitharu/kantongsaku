package main

import "fmt"

func main() {
	var namaMahasiswa, keterangan, buangInput string
	var pilihan, jumlahTransaksi, bulanTercapai int
	var saldo, batasAnggaran, totalPemasukan, totalPengeluaran, nominal float64
	var targetBarang, nabungPerBulan, sisaTarget float64
	var berjalan, isOverBudget, sudahSetAnggaran bool

	berjalan = true
	isOverBudget = false
	sudahSetAnggaran = false

	fmt.Println("===================================================================")
	fmt.Println("  KANTONG SAKU: APLIKASI MANAJEMEN KEUANGAN & ANGGARAN MAHASISWA ")
	fmt.Println("===================================================================")
	fmt.Print("Masukkan nama panggilan Anda (1 kata): ")
	fmt.Scan(&namaMahasiswa)

	for berjalan {
		fmt.Println("\n----------------------------------------------------")
		fmt.Printf("Halo, %s! | Saldo Saat Ini: Rp %.2f\n", namaMahasiswa, saldo)
		if sudahSetAnggaran {
			fmt.Printf("Batas Anggaran: Rp %.2f | Terpakai: Rp %.2f\n", batasAnggaran, totalPengeluaran)
		} else {
			fmt.Println("Batas Anggaran: Belum diatur")
		}
		fmt.Println("----------------------------------------------------")
		fmt.Println("1. Atur / Ubah Batas Anggaran Bulanan")
		fmt.Println("2. Catat Pemasukan")
		fmt.Println("3. Catat Pengeluaran")
		fmt.Println("4. Simulasi Target Tabungan)")
		fmt.Println("5. Lihat Laporan & Status Keuangan")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu (0-5): ")

		_, err := fmt.Scan(&pilihan)
		if err != nil {
			fmt.Scanln(&buangInput)
			fmt.Println("[ERROR] Input tidak valid! Harap masukkan angka 0 sampai 5.")
			continue
		}

		switch pilihan {
		case 1:
			fmt.Print("\nMasukkan batas anggaran pengeluaran bulanan (Rp): ")
			_, err := fmt.Scan(&nominal)
			if err != nil || nominal <= 0 {
				if err != nil {
					fmt.Scanln(&buangInput)
				}
				fmt.Println("[ERROR] Batas anggaran harus berupa angka lebih dari 0!")
			} else {
				batasAnggaran = nominal
				sudahSetAnggaran = true
				if totalPengeluaran > batasAnggaran {
					isOverBudget = true
				} else {
					isOverBudget = false
				}
				fmt.Printf("[SUKSES] Batas anggaran diatur menjadi Rp %.2f\n", batasAnggaran)
			}

		case 2:
			fmt.Print("\nSumber pemasukan (1 kata, misal: Ortu/Gaji/Beasiswa): ")
			fmt.Scan(&keterangan)
			fmt.Print("Masukkan nominal pemasukan (Rp): ")
			_, err := fmt.Scan(&nominal)

			if err != nil || nominal <= 0 {
				if err != nil {
					fmt.Scanln(&buangInput)
				}
				fmt.Println("[ERROR] Nominal pemasukan harus berupa angka positif!")
			} else {
				saldo = saldo + nominal
				totalPemasukan = totalPemasukan + nominal
				jumlahTransaksi = jumlahTransaksi + 1
				fmt.Printf("[SUKSES] Pemasukan (%s) sebesar Rp %.2f berhasil dicatat.\n", keterangan, nominal)
			}

		case 3:
			fmt.Print("\nKeperluan pengeluaran (1 kata, misal: Makan/Kuota/Buku): ")
			fmt.Scan(&keterangan)
			fmt.Print("Masukkan nominal pengeluaran (Rp): ")
			_, err := fmt.Scan(&nominal)

			if err != nil || nominal <= 0 {
				if err != nil {
					fmt.Scanln(&buangInput)
				}
				fmt.Println("[ERROR] Nominal pengeluaran harus berupa angka positif!")
			} else if nominal > saldo {
				fmt.Printf("[ERROR] Saldo tidak mencukupi! Saldo Anda hanya Rp %.2f\n", saldo)
			} else {
				saldo = saldo - nominal
				totalPengeluaran = totalPengeluaran + nominal
				jumlahTransaksi = jumlahTransaksi + 1
				fmt.Printf("[SUKSES] Pengeluaran (%s) sebesar Rp %.2f berhasil dicatat.\n", keterangan, nominal)

				if sudahSetAnggaran && totalPengeluaran > batasAnggaran {
					isOverBudget = true
					fmt.Printf("[PERINGATAN] Pengeluaran Anda sudah melebihi batas anggaran sebesar Rp %.2f!\n", totalPengeluaran-batasAnggaran)
				}
			}

		case 4:
			fmt.Println("\n--- SIMULASI TARGET TABUNGAN ---")
			fmt.Print("Masukkan harga barang/target tabungan (Rp): ")
			_, err1 := fmt.Scan(&targetBarang)
			if err1 != nil || targetBarang <= 0 {
				if err1 != nil {
					fmt.Scanln(&buangInput)
				}
				fmt.Println("[ERROR] Target tabungan harus berupa angka lebih dari 0!")
				break
			}

			fmt.Print("Rencana menabung per bulan (Rp): ")
			_, err2 := fmt.Scan(&nabungPerBulan)
			if err2 != nil || nabungPerBulan <= 0 {
				if err2 != nil {
					fmt.Scanln(&buangInput)
				}
				fmt.Println("[ERROR] Nominal tabungan per bulan harus lebih dari 0!")
				break
			}

			sisaTarget = targetBarang
			bulanTercapai = 0
			for sisaTarget > 0 {
				sisaTarget = sisaTarget - nabungPerBulan
				bulanTercapai = bulanTercapai + 1
			}

			fmt.Printf("[HASIL SIMULASI] Untuk mengumpulkan Rp %.2f dengan tabungan Rp %.2f/bulan,\n", targetBarang, nabungPerBulan)
			fmt.Printf("Anda membutuhkan waktu sekitar %d bulan.\n", bulanTercapai)

		case 5:
			fmt.Println("\n====================================================")
			fmt.Println("             LAPORAN KEUANGAN MAHASISWA             ")
			fmt.Println("====================================================")
			fmt.Printf("Nama Mahasiswa    : %s\n", namaMahasiswa)
			fmt.Printf("Total Transaksi   : %d kali\n", jumlahTransaksi)
			fmt.Printf("Total Pemasukan   : Rp %.2f\n", totalPemasukan)
			fmt.Printf("Total Pengeluaran : Rp %.2f\n", totalPengeluaran)
			fmt.Printf("Sisa Saldo        : Rp %.2f\n", saldo)

			if !sudahSetAnggaran {
				fmt.Println("Status Anggaran   : Batas anggaran belum diatur.")
			} else if isOverBudget {
				fmt.Println("Status Anggaran   : BOROS (Melebihi batas anggaran!)")
			} else {
				fmt.Printf("Status Anggaran   : AMAN (Sisa kuota anggaran: Rp %.2f)\n", batasAnggaran-totalPengeluaran)
			}
			fmt.Println("====================================================")

		case 0:
			fmt.Println("\nTerima kasih telah menggunakan aplikasi ini. Sampai jumpa!")
			berjalan = false

		default:
			fmt.Println("[ERROR] Pilihan menu tidak tersedia. Silakan pilih 0-5.")
		}
	}
}
