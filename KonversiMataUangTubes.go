package main

import "fmt"

func main() {
	// patokan 1 USD
	kursUSD := 1.0
	kursIDR := 18407.0
	kursEUR := 0.93
	kursSGD := 1.30
	kursAUD := 1.53

	var lagi string
	lanjut := true
	for lanjut {
		fmt.Println("=== KONVERSI MATA UANG ===")
		fmt.Println("1. USD")
		fmt.Println("2. IDR")
		fmt.Println("3. EUR")
		fmt.Println("4. SGD")
		fmt.Println("5. AUD")
		fmt.Println("0. Keluar")

		var asal, tujuan int
		var jumlah float64

		fmt.Print("Pilih mata uang ASAL (0-5): ")
		fmt.Scan(&asal)

		if asal == 0 {
			lanjut = false
		} else if asal < 1 || asal > 5 {
			fmt.Println("Pilihan asal tidak valid!")
		} else {
			fmt.Print("Pilih mata uang TUJUAN (1-5): ")
			fmt.Scan(&tujuan)

			if tujuan < 1 || tujuan > 5 {
				fmt.Println("Pilihan tujuan tidak valid!")
			} else if tujuan == asal {
				fmt.Println("Mata uang asal dan tujuan tidak boleh sama!")
			} else {
				fmt.Print("Masukkan jumlah uang: ")
				fmt.Scan(&jumlah)

				if jumlah <= 0 {
					fmt.Println("Jumlah uang harus lebih besar dari 0!")
				} else {

					var rateAsal float64
					var simbolAsal string

					// menentukan kurs dan simbol asal
					if asal == 1 {
						rateAsal = kursUSD
						simbolAsal = "$"
					} else if asal == 2 {
						rateAsal = kursIDR
						simbolAsal = "Rp"
					} else if asal == 3 {
						rateAsal = kursEUR
						simbolAsal = "€"
					} else if asal == 4 {
						rateAsal = kursSGD
						simbolAsal = "S$"
					} else if asal == 5 {
						rateAsal = kursAUD
						simbolAsal = "A$"
					}

					var rateTujuan float64
					var simbolTujuan string

					// menentukan kurs dan simbol tujuan
					if tujuan == 1 {
						rateTujuan = kursUSD
						simbolTujuan = "$"
					} else if tujuan == 2 {
						rateTujuan = kursIDR
						simbolTujuan = "Rp"
					} else if tujuan == 3 {
						rateTujuan = kursEUR
						simbolTujuan = "€"
					} else if tujuan == 4 {
						rateTujuan = kursSGD
						simbolTujuan = "S$"
					} else if tujuan == 5 {
						rateTujuan = kursAUD
						simbolTujuan = "A$"
					}

					hasil := (jumlah / rateAsal) * rateTujuan
					fmt.Println("Hasil konversi:", simbolAsal, jumlah, "=", simbolTujuan, hasil)
					fmt.Println()

					// buat tau berapa lembar yang didapat jika konversi ke IDR
					if tujuan == 2 {
						bulat := int(hasil)
						lembar100rb := bulat / 100000
						sisa := bulat % 100000

						lembar50rb := sisa / 50000
						sisa = sisa % 50000

						fmt.Println("Pecahan Rupiah:", lembar100rb, "lembar 100rb,", lembar50rb, "lembar 50rb (sisa Rp", sisa, ")")
					}

					fmt.Print("Apakah anda ingin melakukan konversi lagi? (y/n): ")
					fmt.Scan(&lagi)
					if lagi != "y" && lagi != "Y" {
						lanjut = false
					}
				}
			}
		}
	}
	fmt.Println("Selesai.")
}
