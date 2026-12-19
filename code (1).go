package main

import "fmt"

func main() {
	var namaTamu, ulangProgram, tambahFasilitas string
	var namaKamar, namaMusim string
	var pilihanKamar, pilihanMusim, pilihanFasilitas, lamaMenginap int
	var hargaDasarKamar, pengaliMusim, tarifKamarDinamis float64
	var totalBiayaKamar, diskonLongStay, totalBiayaFasilitas float64
	var subtotal, pajak, totalAkhir float64
	var pakaiSarapan, pakaiExtraBed, pakaiSpa bool

	ulangProgram = "y"

	// "while" loop transaksi utama
	for ulangProgram == "y" || ulangProgram == "Y" {
		fmt.Println("\n=======================================================")
		fmt.Println("   SISTEM RESERVASI KAMAR HOTEL - TARIF DINAMIS")
		fmt.Println("=======================================================")

		fmt.Print("Masukkan Nama Tamu (1 kata / gunakan_underscore): ")
		fmt.Scan(&namaTamu)

		// 1. "while" loop validasi tipe kamar
		pilihanKamar = 0
		for pilihanKamar < 1 || pilihanKamar > 3 {
			fmt.Println("\n--- Pilih Tipe Kamar ---")
			fmt.Println("1. Standard Room  (Rp 400.000 / malam)")
			fmt.Println("2. Deluxe Room    (Rp 750.000 / malam)")
			fmt.Println("3. Suite Room     (Rp 1.500.000 / malam)")
			fmt.Print("Pilihan Anda (1-3): ")
			fmt.Scan(&pilihanKamar)

			if pilihanKamar < 1 || pilihanKamar > 3 {
				fmt.Println("[ERROR] Pilihan kamar tidak valid! Silakan masukkan angka 1, 2, atau 3.")
			}
		}

		if pilihanKamar == 1 {
			namaKamar = "Standard Room"
			hargaDasarKamar = 400000
		} else if pilihanKamar == 2 {
			namaKamar = "Deluxe Room"
			hargaDasarKamar = 750000
		} else {
			namaKamar = "Suite Room"
			hargaDasarKamar = 1500000
		}

		// 2. "while" loop validasi lama menginap
		lamaMenginap = 0
		for lamaMenginap <= 0 {
			fmt.Print("\nMasukkan Lama Menginap (dalam malam): ")
			fmt.Scan(&lamaMenginap)

			if lamaMenginap <= 0 {
				fmt.Println("[ERROR] Lama menginap harus lebih dari 0 malam!")
			}
		}

		// 3. "while" loop validasi musim liburan
		pilihanMusim = 0
		for pilihanMusim < 1 || pilihanMusim > 3 {
			fmt.Println("\n--- Pilih Musim Liburan ---")
			fmt.Println("1. Low Season   (Hari Biasa - Tarif Normal 1.0x)")
			fmt.Println("2. High Season  (Akhir Pekan - Kenaikan +25% / 1.25x)")
			fmt.Println("3. Peak Season  (Libur Nasional - Kenaikan +50% / 1.5x)")
			fmt.Print("Pilihan Musim (1-3): ")
			fmt.Scan(&pilihanMusim)

			if pilihanMusim < 1 || pilihanMusim > 3 {
				fmt.Println("[ERROR] Pilihan musim tidak valid! Silakan masukkan angka 1, 2, atau 3.")
			}
		}

		if pilihanMusim == 1 {
			namaMusim = "Low Season (1.0x)"
			pengaliMusim = 1.0
		} else if pilihanMusim == 2 {
			namaMusim = "High Season (1.25x)"
			pengaliMusim = 1.25
		} else {
			namaMusim = "Peak Season (1.5x)"
			pengaliMusim = 1.5
		}

		// KALKULASI TARIF KAMAR & DISKON LONG STAY
		tarifKamarDinamis = hargaDasarKamar * pengaliMusim
		totalBiayaKamar = tarifKamarDinamis * float64(lamaMenginap)

		if lamaMenginap >= 5 {
			diskonLongStay = totalBiayaKamar * 0.10
		} else {
			diskonLongStay = 0
		}

		// 4. "while" loop fasilitas tambahan
		totalBiayaFasilitas = 0
		pakaiSarapan = false
		pakaiExtraBed = false
		pakaiSpa = false

		fmt.Print("\nApakah ingin menambah fasilitas tambahan? (y/n): ")
		fmt.Scan(&tambahFasilitas)

		for tambahFasilitas == "y" || tambahFasilitas == "Y" {
			fmt.Println("\n--- Menu Fasilitas Tambahan ---")
			fmt.Println("1. Sarapan / Breakfast  (Rp 100.000 / malam)")
			fmt.Println("2. Extra Bed            (Rp 150.000 / malam)")
			fmt.Println("3. Akses Spa & Gym      (Rp 200.000 / sekali reservasi)")
			fmt.Print("Pilih Fasilitas (1-3): ")
			fmt.Scan(&pilihanFasilitas)

			if pilihanFasilitas == 1 {
				if !pakaiSarapan {
					totalBiayaFasilitas += 100000 * float64(lamaMenginap)
					pakaiSarapan = true
					fmt.Println("-> Berhasil menambahkan fasilitas Sarapan.")
				} else {
					fmt.Println("[PERINGATAN] Fasilitas Sarapan sudah Anda pilih sebelumnya.")
				}
			} else if pilihanFasilitas == 2 {
				if !pakaiExtraBed {
					totalBiayaFasilitas += 150000 * float64(lamaMenginap)
					pakaiExtraBed = true
					fmt.Println("-> Berhasil menambahkan fasilitas Extra Bed.")
				} else {
					fmt.Println("[PERINGATAN] Fasilitas Extra Bed sudah Anda pilih sebelumnya.")
				}
			} else if pilihanFasilitas == 3 {
				if !pakaiSpa {
					totalBiayaFasilitas += 200000
					pakaiSpa = true
					fmt.Println("-> Berhasil menambahkan fasilitas Akses Spa & Gym.")
				} else {
					fmt.Println("[PERINGATAN] Fasilitas Akses Spa & Gym sudah Anda pilih sebelumnya.")
				}
			} else {
				fmt.Println("[ERROR] Pilihan fasilitas tidak valid!")
			}

			if pakaiSarapan && pakaiExtraBed && pakaiSpa {
				fmt.Println("Semua fasilitas tambahan sudah dipilih.")
				tambahFasilitas = "n"
			} else {
				fmt.Print("Ingin menambah fasilitas lainnya? (y/n): ")
				fmt.Scan(&tambahFasilitas)
			}
		}

		// 5. KALKULASI AKHIR & CETAK RINCIAN PEMBAYARAN
		subtotal = (totalBiayaKamar - diskonLongStay) + totalBiayaFasilitas
		pajak = subtotal * 0.11
		totalAkhir = subtotal + pajak

		fmt.Println("\n=======================================================")
		fmt.Println("               RINCIAN RESERVASI HOTEL                 ")
		fmt.Println("=======================================================")
		fmt.Printf("Nama Tamu            : %s\n", namaTamu)
		fmt.Printf("Tipe Kamar           : %s\n", namaKamar)
		fmt.Printf("Musim Menginap       : %s\n", namaMusim)
		fmt.Printf("Lama Menginap        : %d malam\n", lamaMenginap)
		fmt.Printf("Tarif Kamar/Malam    : Rp %.0f\n", tarifKamarDinamis)
		fmt.Println("-------------------------------------------------------")
		fmt.Printf("Total Biaya Kamar    : Rp %.0f\n", totalBiayaKamar)
		fmt.Printf("Diskon Long Stay 10%% : -Rp %.0f\n", diskonLongStay)
		fmt.Printf("Biaya Fasilitas      : Rp %.0f\n", totalBiayaFasilitas)
		fmt.Println("  Fasilitas Dipilih  :")
		if pakaiSarapan {
			fmt.Println("  - Sarapan (Breakfast)")
		}
		if pakaiExtraBed {
			fmt.Println("  - Extra Bed")
		}
		if pakaiSpa {
			fmt.Println("  - Akses Spa & Gym")
		}
		if !pakaiSarapan && !pakaiExtraBed && !pakaiSpa {
			fmt.Println("  - Tidak ada fasilitas tambahan")
		}
		fmt.Println("-------------------------------------------------------")
		fmt.Printf("Subtotal             : Rp %.0f\n", subtotal)
		fmt.Printf("Pajak & Layanan 11%%  : Rp %.0f\n", pajak)
		fmt.Printf("TOTAL PEMBAYARAN     : Rp %.0f\n", totalAkhir)
		fmt.Println("=======================================================")

		fmt.Print("\nApakah ingin melakukan transaksi reservasi lagi? (y/n): ")
		fmt.Scan(&ulangProgram)
	}

	fmt.Println("\nProgram selesai. Terima kasih!")
}
