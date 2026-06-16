package main

import "fmt"

const MAX int = 100

type Sampah struct {
	nama   string
	jenis  string
	jumlah int
	berat  float64
	status string
}

type tabSampah [MAX]Sampah

var dataSampah tabSampah
var jumlahData int = 0

func menu() {
	fmt.Println("\n===== APLIKASI PENGELOLAAN SAMPAH =====")
	fmt.Println("1. Tambah Data")
	fmt.Println("2. Tampilkan Data")
	fmt.Println("3. Cari Data (Sequential Search)")
	fmt.Println("4. Cari Data (Binary Search)")
	fmt.Println("5. Update Data")
	fmt.Println("6. Hapus Data")
	fmt.Println("7. Selection Sort")
	fmt.Println("8. Insertion Sort")
	fmt.Println("9. Statistik Sampah")
	fmt.Println("10. Total Berat Sampah")
	fmt.Println("11. Keluar")
	fmt.Print("Pilih Menu : ")
}

func tambahData(data *tabSampah, n *int)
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

	fmt.Print("Status Daur Ulang : ")
	fmt.Scan(&data[*n].status)

	*n = *n + 1

	fmt.Println("Data berhasil ditambahkan!")
}

func tampilData(data tabSampah, n int)
	var i int
	for i = 0; i < n; i++ {
		fmt.Println("\nData ke-", i+1)
		fmt.Println("Nama   :", data[i].nama)
		fmt.Println("Jenis  :", data[i].jenis)
		fmt.Println("Jumlah :", data[i].jumlah)
		fmt.Println("Berat  :", data[i].berat)
		fmt.Println("Status :", data[i].status)
	}
}

func cariSequential(data tabSampah, n int, nama string) int
	var i int
	for i = 0; i < n; i++ {
		if data[i].nama == nama {
			return i
		}
	}
	return -1
}

func insertionSort(data *tabSampah, n int)
	var i, j int
	var temp Sampah

	for i = 1; i < n; i++ {
		temp = data[i]
		j = i - 1

		for j >= 0 && data[j].nama > temp.nama {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = temp
	}
	fmt.Println("Data berhasil diurutkan dengan Insertion Sort!")
}

func cariBinary(data tabSampah, n int, nama string) int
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

func updateData(data *tabSampah, n int)
	var nama string
	var idx int

	fmt.Print("Nama yang dicari : ")
	fmt.Scan(&nama)

	idx = cariSequential(*data, n, nama)

	if idx == -1 {

		fmt.Println("Data tidak ditemukan!")

	} else {

		fmt.Print("Nama Baru : ")
		fmt.Scan(&data[idx].nama)

		fmt.Print("Jumlah Baru : ")
		fmt.Scan(&data[idx].jumlah)

		fmt.Print("Berat Baru : ")
		fmt.Scan(&data[idx].berat)

		fmt.Print("Status Baru : ")
		fmt.Scan(&data[idx].status)

		fmt.Println("Data berhasil diupdate!")
	}
}

func hapusData(data *tabSampah, n *int)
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
			data[i] = data[i+1]
		}

		*n = *n - 1

		fmt.Println("Data berhasil dihapus!")
	}
}

func selectionSort(data *tabSampah, n int)
	var i, j, idx int
	var temp Sampah

	for i = 0; i < n-1; i++ {
		idx = i

		for j = i + 1; j < n; j++ {
			if data[j].jumlah < data[idx].jumlah {
				idx = j
			}
		}

		temp = data[i]
		data[i] = data[idx]
		data[idx] = temp
	}
	fmt.Println("Data berhasil diurutkan dengan Selection Sort!")
}
