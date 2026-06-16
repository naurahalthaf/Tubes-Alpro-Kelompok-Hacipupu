package main

import "fmt"

const MAX int = 100

type Sampah struct {
	nama   string
	jenis  string
	jumlah int
	berat  float64
	status string
	metode string
}

type tabSampah [MAX]Sampah

var dataSampah tabSampah
var jumlahData int = 0

func menu() {
	fmt.Println("\n===== APLIKASI PENGELOLAAN SAMPAH =====")
	fmt.Println("1. Tambah Data")
	fmt.Println("2. Tampilkan Data")
	fmt.Println("3. Insertion Sort")
	fmt.Println("4. Cari Data (Sequential Search)")
	fmt.Println("5. Cari Data (Binary Search)")
	fmt.Println("6. Update Data")
	fmt.Println("7. Hapus Data")
	fmt.Println("8. Selection Sort")
	fmt.Println("9. Statistik Sampah")
	fmt.Println("10. Total Berat Sampah")
	fmt.Println("11. Keluar")
}

func tambahData(data *tabSampah, n *int) {
	var pilih int

	fmt.Print("Nama Sampah : ")
	fmt.Scan(&data[*n].nama)

	fmt.Println("1. Organik")
	fmt.Println("2. Anorganik")
	fmt.Println("3. B3")
	fmt.Print("Pilih Jenis : ")
	fmt.Scan(&pilih)

	if pilih == 1 {
		data[*n].jenis = "Organik"
	} else if pilih == 2 {
		data[*n].jenis = "Anorganik"
	} else {
		data[*n].jenis = "B3"
	}

	fmt.Print("Jumlah Sampah : ")
	fmt.Scan(&data[*n].jumlah)

	fmt.Print("Berat Sampah : ")
	fmt.Scan(&data[*n].berat)

	fmt.Print("Status Daur Ulang (Ya/Tidak) : ")
	fmt.Scan(&data[*n].status)

	fmt.Print("Metode Daur Ulang : ")
	fmt.Scan(&data[*n].metode)

	*n = *n + 1

	fmt.Println("Data berhasil ditambahkan!")
}

func tampilData(data tabSampah, n int) {
	var i int

	if n == 0 {
		fmt.Println("Data kosong!")
		return
	}

	for i = 0; i < n; i++ {
		fmt.Println("\nData ke-", i+1)
		fmt.Println("Nama   :", data[i].nama)
		fmt.Println("Jenis  :", data[i].jenis)
		fmt.Println("Jumlah :", data[i].jumlah)
		fmt.Println("Berat  :", data[i].berat)
		fmt.Println("Status :", data[i].status)
		fmt.Println("Metode :", data[i].metode)
	}
}

func cariSequential(data tabSampah, n int, nama string) int {
	var i int
	for i = 0; i < n; i++ {
		if data[i].nama == nama {
			return i
		}
	}
	return -1
}

func insertionSort(data *tabSampah, n int) {
	var i, j int
	var temp Sampah

	for i = 1; i < n; i++ {
		temp = (*data)[i]
		j = i - 1

		for j >= 0 && (*data)[j].nama > temp.nama {
			(*data)[j+1] = (*data)[j]
			j--
		}
		(*data)[j+1] = temp
	}
	fmt.Println("Data berhasil diurutkan dengan Insertion Sort!")
}

func cariBinary(data tabSampah, n int, nama string) int {
	var kiri int = 0
	var kanan int = n - 1
	var tengah int

	for kiri <= kanan {
		tengah = (kiri + kanan) / 2

		if data[tengah].nama == nama {
			return tengah
		} else if nama < data[tengah].nama {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}
	return -1
}

func updateData(data *tabSampah, n int) {
	var nama string
	var idx int

	fmt.Print("Nama yang dicari : ")
	fmt.Scan(&nama)

	idx = cariSequential(*data, n, nama)

	if idx == -1 {

		fmt.Println("Data tidak ditemukan!")

	} else {

		fmt.Print("Nama Baru : ")
		fmt.Scan(&(*data)[idx].nama)

		fmt.Print("Jumlah Baru : ")
		fmt.Scan(&(*data)[idx].jumlah)

		fmt.Print("Berat Baru : ")
		fmt.Scan(&(*data)[idx].berat)

		fmt.Print("Status Baru : ")
		fmt.Scan(&(*data)[idx].status)

		fmt.Print("Metode Baru : ")
		fmt.Scan(&(*data)[idx].metode)

		fmt.Println("Data berhasil diupdate!")
	}
}

func hapusData(data *tabSampah, n *int) {
	var nama string
	var idx int
	var i int

	fmt.Print("Nama yang dihapus : ")
	fmt.Scan(&nama)

	idx = cariSequential(*data, *n, nama)

	if idx == -1 {

		fmt.Println("Data tidak ditemukan!")

	} else {

		for i = idx; i < *n-1; i++ {
			(*data)[i] = (*data)[i+1]
		}

		*n--

		fmt.Println("Data berhasil dihapus!")
	}
}

func selectionSort(data *tabSampah, n int) {
	var i, j, idx int
	var temp Sampah

	for i = 0; i < n-1; i++ {
		idx = i

		for j = i + 1; j < n; j++ {
			if (*data)[j].jumlah < (*data)[idx].jumlah {
				idx = j
			}
		}

		temp = (*data)[i]
		(*data)[i] = (*data)[idx]
		(*data)[idx] = temp
	}
	fmt.Println("Data berhasil diurutkan dengan Selection Sort!")
}

func statistikSampah(data tabSampah, n int) {
	var i int
	var organik, anorganik, b3, daurUlang int

	for i = 0; i < n; i++ {
		if data[i].jenis == "Organik" {
			organik += data[i].jumlah
		} else if data[i].jenis == "Anorganik" {
			anorganik += data[i].jumlah
		} else {
			b3 += data[i].jumlah
		}
		if data[i].status == "Ya" {

			daurUlang += data[i].jumlah
		}
	}

	fmt.Println("\n===== STATISTIK SAMPAH =====")
	fmt.Println("Organik               :", organik)
	fmt.Println("Anorganik             :", anorganik)
	fmt.Println("B3                    :", b3)
	fmt.Println("Berhasil Didaur Ulang :", daurUlang)
}

func totalBerat(data tabSampah, n int) float64 {
	if n == 0 {
		return 0
	}
	return data[n-1].berat + totalBerat(data, n-1)
}

func main() {
	var pilih int
	var nama string
	var idx int

	for pilih != 11 {
		menu()
		fmt.Scan(&pilih)

		if pilih == 1 {

			tambahData(&dataSampah, &jumlahData)

		} else if pilih == 2 {

			tampilData(dataSampah, jumlahData)

		} else if pilih == 3 {

			insertionSort(&dataSampah, jumlahData)

		} else if pilih == 4 {

			fmt.Print("Nama yang dicari : ")
			fmt.Scan(&nama)

			idx = cariSequential(dataSampah, jumlahData, nama)

			if idx == -1 {
				fmt.Println("Data tidak ditemukan!")
			} else {
				fmt.Println("Data ditemukan pada indeks", idx)
			}

		} else if pilih == 5 {

			fmt.Print("Nama yang dicari : ")
			fmt.Scan(&nama)

			idx = cariBinary(dataSampah, jumlahData, nama)

			if idx == -1 {
				fmt.Println("Data tidak ditemukan!")
			} else {
				fmt.Println("Data ditemukan pada indeks", idx)
			}

		} else if pilih == 6 {

			updateData(&dataSampah, jumlahData)

		} else if pilih == 7 {

			hapusData(&dataSampah, &jumlahData)

		} else if pilih == 8 {

			selectionSort(&dataSampah, jumlahData)

		} else if pilih == 9 {

			statistikSampah(dataSampah, jumlahData)

		} else if pilih == 10 {

			fmt.Println("Total Berat Sampah :", totalBerat(dataSampah, jumlahData))

		} else if pilih == 11 {

			fmt.Println("Program selesai.")

		} else {

			fmt.Println("Menu tidak tersedia!")
		}
	}
}
