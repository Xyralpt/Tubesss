package main

import "fmt"

const NMAX = 100

type Akun struct {
	layanan  string
	username string
	password string
}

type DataAkun [NMAX]Akun

func tambahAkun(A *DataAkun, n *int) {
	var pilih int
	var valid bool

	pilih = 1

	for pilih == 1 {
		fmt.Println("========================================")
		fmt.Println("           TAMBAH AKUN")
		fmt.Println("========================================")
		fmt.Println()

		// input Data
		fmt.Print("Nama layanan : ")
		fmt.Scan(&A[*n].layanan)

		fmt.Print("Username     : ")
		fmt.Scan(&A[*n].username)
		fmt.Println()

		// input Password sekaligus mengecek apakah passwordnya minimal 8 karakter atau tidak
		fmt.Println("Password harus berisi minimal 8 karakter!")
		valid = false
		for !valid {
			fmt.Print("Password     : ")
			fmt.Scan(&A[*n].password)

			if len(A[*n].password) >= 8 {
				valid = true
			} else {
				fmt.Println("Password harus berisi minimal 8 karakter!")
			}
		}

		(*n)++
		fmt.Println("Akun berhasil ditambahkan")

		fmt.Println()
		fmt.Println("1. Tambah akun lagi")
		fmt.Println("2. Kembali ke menu utama")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)
	}
}

func tampilkanSemua(A DataAkun, n int) {
	var kategori,i,pass,idx,pilih int
	var temp Akun

	pilih = 1

	for pilih == 1 {
		if n == 0 {
			fmt.Println("Belum ada data akun")
			return
		}

		fmt.Println("1. Terbaru")
		fmt.Println("2. Layanan")
		fmt.Println("3. Username")
		fmt.Print("Masukkan kategori: ")
		fmt.Scan(&kategori)

        // insertion sort berdasarkan layanan secara ascending
		if kategori == 2 {
			for pass = 1; pass < n; pass++ {
				temp = A[pass]
				i = pass - 1
				for i >= 0 && A[i].layanan > temp.layanan {
					A[i+1] = A[i]
					i--
				}
				A[i+1] = temp
			}
	    //selection sort berdasarkan username secara ascending
		} else if kategori == 3 {
			for pass = 0; pass < n-1; pass++ {
				idx = pass
				for i = pass + 1; i < n; i++ {
					if A[i].username < A[idx].username {
						idx = i
					}
				}
				temp = A[pass]
				A[pass] = A[idx]
				A[idx] = temp
			}
		}
        // hasil output setelah selesai di sorting
		fmt.Println("========================================")
		fmt.Println("          DAFTAR AKUN")
		fmt.Println("========================================")

		for i = 0; i < n; i++ {
			fmt.Println("Akun ke-", i+1)
			fmt.Println("Layanan :", A[i].layanan)
			fmt.Println("Username:", A[i].username)
			fmt.Println("Password: ********")
			fmt.Println("----------------------------------------")
		}

		fmt.Println()
		fmt.Println("1. Tampilkan lagi")
		fmt.Println("2. Kembali ke menu utama")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)
	}
}
func cariAkun(A DataAkun, n int) {
	var cari,muncul string
	var kiri,kanan,mid,pass,idx,i,pilih int
	var temp Akun

	pilih = 1

	for pilih == 1 {
		if n == 0 {
			fmt.Println("Belum ada data akun")
			return
		}
		// mengurutkan data menggunakan selection sort sebelum masuk ke binary search
		for pass = 0; pass < n-1; pass++ {
			idx = pass

			for i = pass + 1; i < n; i++ {
				if A[i].layanan < A[idx].layanan {
					idx = i
				}
			}
			temp = A[pass]
			A[pass] = A[idx]
			A[idx] = temp
		}

		fmt.Print("Masukkan nama layanan: ")
		fmt.Scan(&cari)

		kiri = 0
		kanan = n - 1
        
		// binary search 
		for kiri <= kanan {
			mid = (kiri + kanan) / 2
			if A[mid].layanan == cari {
	        fmt.Println("Data ditemukan")
	        fmt.Println("Layanan :", A[mid].layanan)
	        fmt.Println("Username:", A[mid].username)

	        fmt.Println()
	        fmt.Println("Tampilkan password ?(Y/N)")
	        fmt.Print("Pilih: ")
	        fmt.Scan(&muncul)

	           if muncul == "Y" || muncul == "y"  {
		       fmt.Println("Password:", A[mid].password)
	            }
	             break
			} else if A[mid].layanan < cari {
				kiri = mid + 1
			} else {
				kanan = mid - 1
			}
		}
		if kiri > kanan {
			fmt.Println("Data tidak ditemukan")
		}

		fmt.Println()
		fmt.Println("1. Cari akun lagi")
		fmt.Println("2. Kembali ke menu utama")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)
	}
}
func ubahPassword(A *DataAkun, n int) {
	var cari,baru string
	var ketemu,valid bool
	var i,pilih int

	pilih = 1

	for pilih == 1 {
		if n == 0 {
			fmt.Println("Belum ada data akun")
			return
		}
		fmt.Print("Masukkan layanan: ")
		fmt.Scan(&cari)

		i = 0
		ketemu = false
		valid = false
		
		// sequential search untuk mencari layanan yang mau diubah passwordnya
		for i < n && !ketemu {
			if A[i].layanan == cari {
				ketemu = true
			} else {
				i++
			}
		}
		if ketemu {
			fmt.Println("Password lama:", A[i].password)
			for !valid {
				fmt.Print("Password baru: ")
				fmt.Scan(&baru)

				if baru == A[i].password {
					fmt.Println("Password baru tidak boleh sama dengan password lama!")
				} else if len(baru) < 8 {
					fmt.Println("Password harus berisi minimal 8 karakter!")
				} else {
					A[i].password = baru
					valid = true
				}
			}
			fmt.Println("Password berhasil diubah")
		} else {
			fmt.Println("Data tidak ditemukan")
		}

		fmt.Println()
		fmt.Println("1. Ubah password lagi")
		fmt.Println("2. Kembali ke menu utama")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)
	}
}
func hapusAkun(A *DataAkun, n *int) {
	var layanan string
	var temp DataAkun
	var i,j,pilih int
	var ketemu bool

	pilih = 1

	for pilih == 1 {
		fmt.Println("========================================")
		fmt.Println("            HAPUS AKUN")
		fmt.Println("========================================")

		if *n == 0 {
			fmt.Println("Belum ada data akun")
			return
		}
		fmt.Print("Masukkan nama layanan yang ingin dihapus: ")
		fmt.Scan(&layanan)

		ketemu = false
		j = 0
		// menyalin seluruh data kecuali akun yang dihapus
		for i = 0; i < *n; i++ {
			if A[i].layanan == layanan {
				ketemu = true
			} else {
				temp[j] = A[i]
				j++
			}
		}
		if ketemu {
			// menyalin kembali data yang tersisa ke array utama
			for i = 0; i < j; i++ {
				A[i] = temp[i]
			}
			*n = j
			fmt.Println("Akun berhasil dihapus")
		} else {
			fmt.Println("Data tidak ditemukan")
		}

		fmt.Println()
		fmt.Println("1. Hapus akun lagi")
		fmt.Println("2. Kembali ke menu utama")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)
	}
}
func main() {
	var data DataAkun
	var jumlahAkun, pilih int

	jumlahAkun = 0

	for pilih != 6 {
		fmt.Println()
		fmt.Println("========================================")
		fmt.Println("     APLIKASI MANAJEMEN PASSWORD")
		fmt.Println("========================================")
		fmt.Println("1. Tambah Akun")
		fmt.Println("2. Cari Akun")
		fmt.Println("3. Ubah Password")
		fmt.Println("4. Tampilkan Semua Akun")
		fmt.Println("5. Hapus Akun")
		fmt.Println("6. Keluar")
		fmt.Println("========================================")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			tambahAkun(&data,&jumlahAkun)
		case 2:
			cariAkun(data,jumlahAkun)
		case 3:
			ubahPassword(&data,jumlahAkun)
		case 4:
			tampilkanSemua(data,jumlahAkun)
		case 5:
			hapusAkun(&data,&jumlahAkun)
		case 6:
			fmt.Println("Terima kasih telah menggunakan program")
		}
	}
}
