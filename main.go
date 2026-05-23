package main
import "fmt"

type BahanMakanan struct {
	Nama              string
	Kategori          string
	JumlahStok        int
	TanggalKedaluwarsa int // format: YYYYMMDD
}

const NMAX = 1000
var daftarBahan [NMAX]BahanMakanan
var jumlahData int

var totalBahanDigunakan int

func tambahBahan() {
	var n int
	fmt.Print("Masukkan jumlah data yang ingin diinput: ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		if jumlahData < NMAX {
			fmt.Printf("\n--- Input Data ke-%d ---\n", jumlahData+1)
			fmt.Print("Nama Bahan: ")
			fmt.Scan(&daftarBahan[jumlahData].Nama)
			fmt.Print("Kategori (Contoh: Sayur/Daging/Buah): ")
			fmt.Scan(&daftarBahan[jumlahData].Kategori)
			fmt.Print("Jumlah Stok: ")
			fmt.Scan(&daftarBahan[jumlahData].JumlahStok)
			fmt.Print("Tgl Kedaluwarsa (YYYYMMDD): ")
			fmt.Scan(&daftarBahan[jumlahData].TanggalKedaluwarsa)
			jumlahData++
		} else {
			fmt.Println("Kapasitas penyimpanan penuh!")
			break
		}
	}
	fmt.Println("\nSemua data berhasil diinput.")
}

func tampilkanSemua() {
	if jumlahData == 0 {
		fmt.Println("\nData kosong.")
		return
	}
	fmt.Println("\n======================================================================")
	fmt.Printf("%-3s | %-15s | %-12s | %-10s | %-10s\n", "No", "Nama Bahan", "Kategori", "Stok", "Kedaluwarsa")
	fmt.Println("----------------------------------------------------------------------")
	for i := 0; i < jumlahData; i++ {
		fmt.Printf("%-3d | %-15s | %-12s | %-10d | %-10d\n",
			i+1, daftarBahan[i].Nama, daftarBahan[i].Kategori, daftarBahan[i].JumlahStok, daftarBahan[i].TanggalKedaluwarsa)
	}
	fmt.Println("======================================================================")
}

func updateBahan() {
	var nomor int
	tampilkanSemua()
	if jumlahData == 0 {
		return
	}

	fmt.Print("Masukkan nomor data yang ingin diubah: ")
	fmt.Scan(&nomor)

	if nomor > 0 && nomor <= jumlahData {
		idx := nomor - 1
		fmt.Printf("Data lama: %s (Kategori: %s, Stok: %d)\n", daftarBahan[idx].Nama, daftarBahan[idx].Kategori, daftarBahan[idx].JumlahStok)
		fmt.Print("Nama Baru: ")
		fmt.Scan(&daftarBahan[idx].Nama)
		fmt.Print("Kategori Baru: ")
		fmt.Scan(&daftarBahan[idx].Kategori)
		fmt.Print("Stok Baru: ")
		fmt.Scan(&daftarBahan[idx].JumlahStok)
		fmt.Print("Tgl Kedaluwarsa Baru (YYYYMMDD): ")
		fmt.Scan(&daftarBahan[idx].TanggalKedaluwarsa)
		fmt.Println("Data berhasil diperbarui.")
	} else {
		fmt.Println("Nomor tidak valid.")
	}
}

func hapusBahan() {
	var nomor int
	tampilkanSemua()
	if jumlahData == 0 {
		return
	}

	fmt.Print("Masukkan nomor data yang ingin dihapus/digunakan: ")
	fmt.Scan(&nomor)

	if nomor > 0 && nomor <= jumlahData {
		idx := nomor - 1
		totalBahanDigunakan += daftarBahan[idx].JumlahStok

		for i := idx; i < jumlahData-1; i++ {
			daftarBahan[i] = daftarBahan[i+1]
		}
		jumlahData--
		fmt.Println("Data berhasil dihapus/digunakan.")
	} else {
		fmt.Println("Nomor tidak valid.")
	}
}

func urutkanTanggalSelection() {
	for i := 0; i < jumlahData-1; i++ {
		idxMin := i
		for j := i + 1; j < jumlahData; j++ {
			if daftarBahan[j].TanggalKedaluwarsa < daftarBahan[idxMin].TanggalKedaluwarsa {
				idxMin = j
			}
		}
		daftarBahan[i], daftarBahan[idxMin] = daftarBahan[idxMin], daftarBahan[i]
	}
	fmt.Println("\n[INFO] Data diurutkan berdasarkan Tanggal Kedaluwarsa Terdekat (Selection Sort).")
}

func urutkanStokInsertion() {
	for i := 1; i < jumlahData; i++ {
		key := daftarBahan[i]
		j := i - 1
		for j >= 0 && daftarBahan[j].JumlahStok < key.JumlahStok {
			daftarBahan[j+1] = daftarBahan[j]
			j = j - 1
		}
		daftarBahan[j+1] = key
	}
	fmt.Println("\n[INFO] Data diurutkan berdasarkan Jumlah Stok Terbanyak (Insertion Sort).")
}

func urutkanBerdasarkanNama() {
	for i := 0; i < jumlahData-1; i++ {
		idxMin := i
		for j := i + 1; j < jumlahData; j++ {
			if daftarBahan[j].Nama < daftarBahan[idxMin].Nama {
				idxMin = j
			}
		}
		daftarBahan[i], daftarBahan[idxMin] = daftarBahan[idxMin], daftarBahan[i]
	}
}

func sequentialSearch(target string) int {
	for i := 0; i < jumlahData; i++ {
		if daftarBahan[i].Nama == target {
			return i
		}
	}
	return -1
}

func binarySearch(target string) int {
	low := 0
	high := jumlahData - 1

	for low <= high {
		mid := (low + high) / 2
		if daftarBahan[mid].Nama == target {
			return mid
		} else if daftarBahan[mid].Nama < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

func menuCariBahan() {
	if jumlahData == 0 {
		fmt.Println("\nData masih kosong.")
		return
	}

	var namaDicari string
	var metode int

	fmt.Print("\nMasukkan nama bahan makanan yang dicari: ")
	fmt.Scan(&namaDicari)

	fmt.Println("Pilih Metode Pencarian:")
	fmt.Println("1. Sequential Search")
	fmt.Println("2. Binary Search (Otomatis mengurutkan data terlebih dahulu)")
	fmt.Print("Pilih (1-2): ")
	fmt.Scan(&metode)

	var hasilIdx int = -1

	if metode == 1 {
		hasilIdx = sequentialSearch(namaDicari)
	} else if metode == 2 {
		urutkanBerdasarkanNama() 
		hasilIdx = binarySearch(namaDicari)
	} else {
		fmt.Println("Metode tidak tersedia.")
		return
	}

	if hasilIdx != -1 {
		fmt.Println("\n=== DATA DITEMUKAN ===")
		fmt.Printf("Nama Bahan : %s\n", daftarBahan[hasilIdx].Nama)
		fmt.Printf("Kategori   : %s\n", daftarBahan[hasilIdx].Kategori)
		fmt.Printf("Stok       : %d\n", daftarBahan[hasilIdx].JumlahStok)
		fmt.Printf("Kedaluwarsa: %d\n", daftarBahan[hasilIdx].TanggalKedaluwarsa)
	} else {
		fmt.Println("\nBahan makanan tidak ditemukan.")
	}
}

func menuLaporanDanAlert() {
	var tanggalHariIni int
	fmt.Print("Masukkan tanggal hari ini (YYYYMMDD) untuk validasi kedaluwarsa: ")
	fmt.Scan(&tanggalHariIni)

	totalStokTersedia := 0
	for i := 0; i < jumlahData; i++ {
		totalStokTersedia += daftarBahan[i].JumlahStok
	}

	fmt.Println("\n=======================================================")
	fmt.Println("            LAPORAN MANAJEMEN STOK BAHAN               ")
	fmt.Println("=======================================================")
	fmt.Printf("Total jenis bahan makanan tersedia : %d jenis\n", jumlahData)
	fmt.Printf("Total kuantitas stok saat ini      : %d item\n", totalStokTersedia)
	fmt.Printf("Total akumulasi bahan telah digunakan: %d item\n", totalBahanDigunakan)
	fmt.Println("-------------------------------------------------------")
	
	fmt.Println("SISTEM PERINGATAN KEDALUWARSA (ALERT SYSTEM):")
	adaAlert := false
	for i := 0; i < jumlahData; i++ {
		if daftarBahan[i].TanggalKedaluwarsa <= tanggalHariIni+3 {
			fmt.Printf("PERINGATAN %s (Kategori: %s) mendekati/sudah kedaluwarsa! (Exp: %d)\n", 
				daftarBahan[i].Nama, daftarBahan[i].Kategori, daftarBahan[i].TanggalKedaluwarsa)
			adaAlert = true
		}
	}
	if !adaAlert {
		fmt.Println("Semua bahan makanan dalam kondisi aman.")
	}
	fmt.Println("=======================================================")
}

func main() {
	var pilihan int
	running := true

	for running {
		fmt.Println("\n=== APLIKASI STOK BAHAN MAKANAN ===")
		fmt.Println("1. Tambah Data Bahan (Create)")
		fmt.Println("2. Tampilkan Semua Data (Read)")
		fmt.Println("3. Ubah Data Bahan (Update)")
		fmt.Println("4. Hapus/Gunakan Data Bahan (Delete)")
		fmt.Println("5. Cari Bahan Makanan (Searching)")
		fmt.Println("6. Urutkan berdasarkan Tanggal Kedaluwarsa Terdekat (Selection Sort)")
		fmt.Println("7. Urutkan berdasarkan Jumlah Stok Terbanyak (Insertion Sort)")
		fmt.Println("8. Lihat Laporan & Peringatan Kedaluwarsa (Reporting & Alert)")
		fmt.Println("9. Keluar")
		fmt.Print("Pilih menu (1-9): ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahBahan()
		case 2:
			tampilkanSemua()
		case 3:
			updateBahan()
		case 4:
			hapusBahan()
		case 5:
			menuCariBahan()
		case 6:
			urutkanTanggalSelection()
			tampilkanSemua()
		case 7:
			urutkanStokInsertion()
			tampilkanSemua()
		case 8:
			menuLaporanDanAlert()
		case 9:
			fmt.Println("Terima kasih!")
			running = false
		default:
			fmt.Println("Pilihan tidak tersedia. Silakan pilih menu yang benar.")
		}
	}
}