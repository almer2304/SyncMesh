package main

import (
	"bufio"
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

	writer := bufio.NewWriter(conn)

	// KIRIM BARIS 1: Nama File
	fmt.Fprintf(writer, "%s\n", stat.Name())
	writer.Flush() // Pastikan terkirim

	// KIRIM BARIS 2: Ukuran File
	fmt.Fprintf(writer, "%d\n", fileSize)
	writer.Flush() // Pastikan terkirim

	// KIRIM BARIS 3: Isi File (Streaming)
	fmt.Printf("Mengirim file %s (%d bytes)...\n", stat.Name(), fileSize)
	_, err = io.CopyN(conn, file, fileSize)
	if err != nil {
		fmt.Printf("Gagal mengirim file: %v\n", err)
		return
	}

	fmt.Println("File terkirim!")
}