package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:3000")
	if err != nil {
		fmt.Printf("Gagal connect ke server: %v\n", err)
		return
	}
	defer conn.Close()

	// Buka file (pastikan file foto.jpg ada di folder yang sama dengan client)
	file, err := os.Open("foto.jpg")
	if err != nil {
		fmt.Printf("Gagal membuka file: %v\n", err)
		return
	}
	defer file.Close()

	stat, _ := file.Stat()
	fileSize := stat.Size()

	hash, err := calculateFileHash("foto.jpg")
	if err != nil{
		fmt.Printf("Gagal menghitung hash: %v", err)
	}
	fmt.Printf("Hasil hash: %s\n", hash[:8])

	writer := bufio.NewWriter(conn)
	reader := bufio.NewReader(conn)

	fmt.Fprintf(writer, "%s\n", stat.Name())
	fmt.Fprintf(writer, "%d\n", fileSize)
	fmt.Fprintf(writer, "%s\n", hash)
	writer.Flush() // Pastikan terkirim

	response, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Gagal membaca response: %v", err)
		return
	}

	if response == "SKIP\n"{
		fmt.Println("Server sudah memiliki file ini")
		return
	}

	fmt.Printf("mengirim file %s (%d bytes)\n", stat.Name(), fileSize)
	if _, err := io.CopyN(conn, file, fileSize); err != nil {
		fmt.Printf("Gagal mengirim file: %v", err)
		return
	}

	fmt.Println("File terkirim!")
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