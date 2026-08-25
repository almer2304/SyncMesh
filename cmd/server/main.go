package main

import (
	"bufio" // Package untuk membaca data teks dengan mudah
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io" // Package untuk streaming/copy data
	"net"
	"os" // Package untuk membuat file di sistem operasi
	"path/filepath"
	"strconv" // Untuk convert string ke integer
)

var fileManifest = map[string]bool{}
func main(){
	loadExistingFiles()
	listener, err := net.Listen("tcp", ":3000")
	if err != nil{
		fmt.Printf("Gagal melakukan koneksi: %v", err)
	}
	defer listener.Close()

	fmt.Println("Server Berhasil terhubung ke port 3000")
	for{
		conn, err := listener.Accept()
		if err != nil{
			continue
		}

		go HandleConnection(conn)
	}
}

func HandleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Printf("Client baru terhubung dari: %s\n", conn.RemoteAddr())

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	// 1. BACA NAMA FILE (sampai ketemu '\n')
	fileName, err := readLine(reader)
	if err != nil {
		fmt.Printf("Gagal membaca nama file: %v\n", err)
		return
	}

	// 2. BACA UKURAN FILE (sampai ketemu '\n')
	sizeStr, err := readLine(reader)
	if err != nil {
		fmt.Printf("Gagal membaca ukuran file: %v\n", err)
		return
	}

	// Convert ukuran dari string ke int64
	fileSize, err := strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		fmt.Printf("Ukuran file tidak valid: %v\n", err)
		return
	}

	fileHash, err := readLine(reader)
	if err != nil {
		fmt.Printf("Gagal membaca hash file: %v", err)
		return
	}

	fmt.Printf("Menerima file: %s (Ukuran: %d bytes, Hash: %s...)\n", fileName, fileSize, fileHash[:8])

	if _, exists := fileManifest[fileHash]; exists{
		fmt.Println("File sudah ada di server. Menolak pengiriman")
		fmt.Printf("Isi fileManifest: %v", fileManifest)
		writer.WriteString("SKIP\n")
		writer.Flush()
		return
	}
	writer.WriteString("OK\n")
	writer.Flush()

	// 3. PERSIAPKAN PENYIMPANAN FILE
	err = os.MkdirAll("./received", os.ModePerm)
	if err != nil {
		fmt.Printf("Gagal membuat folder: %v\n", err)
		return
	}

	outFile, err := os.Create("./received/" + fileName)
	if err != nil {
		fmt.Printf("Gagal membuat file: %v\n", err)
		return
	}
	defer outFile.Close()

	// 4. STREAMING DATA
	bytesWritten, err := io.CopyN(outFile, reader, fileSize)
	if err != nil {
		fmt.Printf("Koneksi terputus di tengah transfer: %v\n", err)
		os.Remove("./received/" + fileName)
		return
	}

	if bytesWritten != fileSize {
		fmt.Printf("Jumlah bytes tidak cocok! (Diterima %d, seharusnya %d)\n", bytesWritten, fileSize)
		os.Remove("./received/" + fileName)
		return
	}

	if bytesWritten == fileSize{
		fileManifest[fileHash] = true
		fmt.Printf("Berhasil menyimpan file %s: (%d bytes)\n", fileName, fileSize)
	}
}

// Fungsi bantuan untuk membaca string sampai newline tanpa merusak aliran data
func readLine(reader *bufio.Reader) (string, error) {
	var line []byte
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err // Koneksi putus atau error
		}
		if b == '\n' {
			break // Selesai, ketemu akhir baris
		}
		line = append(line, b)
	}
	return string(line), nil
}

func calculateFileHash(path string) (string, error){
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil{
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func loadExistingFiles(){
	files, err := os.ReadDir("./received")
	if err != nil {
		return
	}
	for _, file := range files{
		if !file.IsDir(){
			hash, _ := calculateFileHash(filepath.Join("./received", file.Name()))
			fileManifest[hash] = true
			fmt.Printf("Loaded existing file : %s (Hash: %s...\n)", file, hash[:8])
		}
	}
}