package main

import "fmt"

const NMAX = 100

type Akun struct {
	layanan string
	username string
	password string
}

type DataAkun [NMAX]Akun

func tambahAkun(A *DataAkun, n *int) {
	fmt.Println("========================================")
	fmt.Println("           TAMBAH AKUN")
	fmt.Println("========================================")
	fmt.Println()
	

	fmt.Print("Nama layanan : ")
	fmt.Scan(&A[*n].layanan)

	fmt.Print("Username     : ")
	fmt.Scan(&A[*n].username)
	fmt.Println()
    fmt.Println("Password harus berisi minimal 8 karakter!")
	for {
		fmt.Print("Password     : ")
		fmt.Scan(&A[*n].password)

		if len(A[*n].password) >= 8 {
			break
		}

		fmt.Println("Password harus berisi minimal 8 karakter!")
	}

	(*n)++
	fmt.Println("Akun berhasil ditambahkan")
}
func tampilkanSemua(A DataAkun, n int) {
	var kategori,i,pass,idx int
	var temp Akun

	fmt.Println("1. Terbaru")
	fmt.Println("2. Layanan")
	fmt.Println("3. Username")
	fmt.Print("Masukkan kategori: ")
	fmt.Scan(&kategori)

	if kategori == 2 {

		// Insertion Sort berdasarkan layanan
		for pass = 1; pass < n; pass++ {
			temp = A[pass]
			i = pass - 1

			for i >= 0 && A[i].layanan > temp.layanan {
				A[i+1] = A[i]
				i--
			}

			A[i+1] = temp
		}

	} else if kategori == 3 {

		// Selection Sort berdasarkan username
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

	fmt.Println("========================================")
	fmt.Println("          DAFTAR AKUN")
	fmt.Println("========================================")

	if n == 0 {
		fmt.Println("Belum ada data akun")
		return
	}

	for i = 0; i < n; i++ {
		fmt.Println("Akun ke-", i+1)
		fmt.Println("Layanan :", A[i].layanan)
		fmt.Println("Username:", A[i].username)
		fmt.Println("Password: ********")
		fmt.Println("----------------------------------------")
	}
}

func cariAkun(A DataAkun, n int) {
	var cari string
	var kiri,kanan,mid,pass,idx,i int
	var temp Akun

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

	for kiri <= kanan {
		mid = (kiri + kanan) / 2

		if A[mid].layanan == cari {
			fmt.Println("Data ditemukan")
			fmt.Println("Layanan :", A[mid].layanan)
			fmt.Println("Username:", A[mid].username)
			fmt.Println("Password:", A[mid].password)
			return
		} else if A[mid].layanan < cari {
			kiri = mid + 1
		} else {
			kanan = mid - 1
		}
	}

	fmt.Println("Data tidak ditemukan")
}

func ubahPassword(A *DataAkun, n int) {
	var cari, baru string
	var ketemu, valid bool
	var i int

	fmt.Print("Masukkan layanan: ")
	fmt.Scan(&cari)

	i = 0
	ketemu = false
	valid = false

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

			if len(baru) >= 8 {
				A[i].password = baru
				valid = true
			} else {
				fmt.Println("Password harus berisi minimal 8 karakter!")
			}
		}

		fmt.Println("Password berhasil diubah")
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}
func main() {
	var data DataAkun
	var n, pilih int

	n = 0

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
			tambahAkun(&data, &n)
		case 2:
			cariAkun(data, n)
		case 3:
			ubahPassword(&data, n)
		case 4:
			tampilkanSemua(data, n)
		case 5:
			hapusAkun(&data, &n)
		case 6:
			fmt.Println("Terima kasih telah menggunakan program")
		}
	}
}
