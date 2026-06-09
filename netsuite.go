package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	for {
		fmt.Println("\n=== NETSUITE NETWORK TOOL (Mr.Rm19) ===")
		fmt.Println("\n=== https://github.com/Rm19x ===")
		fmt.Println("1. Group Chat (UDP) ")
		fmt.Println("2. Private Chat (TCP) ")
		fmt.Println("3. Port Scanner ")
		fmt.Println("4. Kirim File / File Sender")
		fmt.Println("5. Terima File / File Receiver ")
		fmt.Println("6. DNS Lookup ")
		fmt.Println("7. Reverse DNS Lookup")
		fmt.Println("8. Cek IP Publik ")
		fmt.Println("9. Cetak Interface Jaringan Lokal")
		fmt.Println("10. LAN Scanner / Ping Sweep")
		fmt.Println("11. Monitor Koneksi Aktif / Netstat Sederhana")
		fmt.Println("12. Multi-User Chat Room Server & Client")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih opsi: ")

		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			runUDP()
		case "2":
			runTCP()
		case "3":
			runPortScanner()
		case "4":
			runFileSender()
		case "5":
			runFileReceiver()
		case "6":
			runDNSLookup()
		case "7":
			runReverseDNS()
		case "8":
			runPublicIPChecker()
		case "9":
			runLocalInterfaces()
		case "10":
			runLANScanner()
		case "11":
			runConnectionMonitor()
		case "12":
			runChatRoomMenu()
		case "0":
			fmt.Println("Keluar dari program.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

// ============================================================================
// --- BAGIAN FUNGSI BAWAAN (TIDAK DIUBAH) ---
// ============================================================================

func runUDP() {
	fmt.Print("Masukkan port untuk listen (contoh 9000): ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	port := scanner.Text()

	addr, _ := net.ResolveUDPAddr("udp", ":"+port)
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		fmt.Println("Gagal listen:", err)
		return
	}
	defer conn.Close()

	go func() {
		buf := make([]byte, 1024)
		for {
			n, _, _ := conn.ReadFromUDP(buf)
			fmt.Printf("\n[Group]: %s\n> ", string(buf[:n]))
		}
	}()

	fmt.Print("Masukkan port tujuan untuk kirim (contoh 9001): ")
	scanner.Scan()
	destPort := scanner.Text()
	sendAddr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:"+destPort)

	fmt.Println("Mulai chat (ketik pesan):")
	for scanner.Scan() {
		msg := scanner.Text()
		conn.WriteToUDP([]byte(msg), sendAddr)
	}
}

func runTCP() {
	fmt.Print("Pilih [1] Jadi Server atau [2] Jadi Client: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	subChoice := scanner.Text()

	if subChoice == "1" {
		ln, err := net.Listen("tcp", ":8080")
		if err != nil {
			fmt.Println("Gagal membuka server:", err)
			return
		}
		defer ln.Close()
		fmt.Println("Menunggu koneksi di port 8080...")
		conn, _ := ln.Accept()
		handleTCP(conn)
	} else {
		fmt.Print("Masukkan IP Server: ")
		scanner.Scan()
		ip := scanner.Text()
		conn, err := net.Dial("tcp", ip+":8080")
		if err != nil {
			fmt.Println("Gagal terhubung ke server:", err)
			return
		}
		handleTCP(conn)
	}
}

func handleTCP(conn net.Conn) {
	defer conn.Close()
	fmt.Println("Terhubung! Ketik pesan:")
	go func() {
		reader := bufio.NewReader(conn)
		for {
			msg, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("\nKoneksi terputus.")
				return
			}
			fmt.Printf("\n[Lawan]: %s> ", msg)
		}
	}()
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		fmt.Fprintf(conn, scanner.Text()+"\n")
	}
}

// ============================================================================
// --- PENGEMBANGAN FITUR-FITUR BARU YANG DIPILIH ---
// ============================================================================

// Fitur 1: Port Scanner
func runPortScanner() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan target IP/Domain: ")
	scanner.Scan()
	target := scanner.Text()

	fmt.Print("Masukkan port awal (misal 1): ")
	scanner.Scan()
	startPort, _ := strconv.Atoi(scanner.Text())

	fmt.Print("Masukkan port akhir (misal 1024): ")
	scanner.Scan()
	endPort, _ := strconv.Atoi(scanner.Text())

	fmt.Printf("Memindai %s dari port %d sampai %d...\n", target, startPort, endPort)
	
	var wg sync.WaitGroup
	for port := startPort; port <= endPort; port++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			address := fmt.Sprintf("%s:%d", target, p)
			conn, err := net.DialTimeout("tcp", address, 500*time.Millisecond)
			if err == nil {
				fmt.Printf("[+] Port %d TERBUKA\n", p)
				conn.Close()
			}
		}(port)
	}
	wg.Wait()
	fmt.Println("Pemindaian selesai.")
}

// Fitur 4: File Sender
func runFileSender() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan IP Penerima: ")
	scanner.Scan()
	ip := scanner.Text()

	fmt.Print("Masukkan Port Penerima (contoh 8888): ")
	scanner.Scan()
	port := scanner.Text()

	fmt.Print("Masukkan jalur/path file yang akan dikirim: ")
	scanner.Scan()
	filePath := scanner.Text()

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Gagal membuka file:", err)
		return
	}
	defer file.Close()

	fileInfo, _ := file.Stat()
	
	conn, err := net.Dial("tcp", ip+":"+port)
	if err != nil {
		fmt.Println("Gagal terhubung ke penerima:", err)
		return
	}
	defer conn.Close()

	// Kirim nama file dan ukuran terlebih dahulu sebagai header terpisah metadata
	fmt.Fprintf(conn, "%s:%d\n", fileInfo.Name(), fileInfo.Size())

	fmt.Println("Mengirim file...")
	n, err := io.Copy(conn, file)
	if err != nil {
		fmt.Println("Gagal mentransfer data:", err)
		return
	}
	fmt.Printf("Berhasil mengirim %d bytes dari file %s\n", n, fileInfo.Name())
}

// Fitur 5: File Receiver
func runFileReceiver() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan Port untuk mendengarkan transfer file (contoh 8888): ")
	scanner.Scan()
	port := scanner.Text()

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Gagal membuka port listener:", err)
		return
	}
	defer ln.Close()

	fmt.Printf("Menunggu kiriman file di port %s...\n", port)
	conn, err := ln.Accept()
	if err != nil {
		fmt.Println("Gagal menerima koneksi:", err)
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	header, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Gagal membaca meta data berkas:", err)
		return
	}

	parts := strings.Split(strings.TrimSpace(header), ":")
	if len(parts) < 2 {
		fmt.Println("Format data metadata tidak valid.")
		return
	}
	fileName := parts[0]

	outArr, err := os.Create("diterima_" + fileName)
	if err != nil {
		fmt.Println("Gagal membuat file penampung:", err)
		return
	}
	defer outArr.Close()

	fmt.Printf("Menerima file %s...\n", fileName)
	_, err = io.Copy(outArr, reader)
	if err != nil {
		fmt.Println("Penyalinan data terganggu:", err)
		return
	}
	fmt.Printf("File berhasil disimpan dengan nama: diterima_%s\n", fileName)
}

// Fitur 6: DNS Lookup
func runDNSLookup() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan nama domain (contoh google.com): ")
	scanner.Scan()
	domain := scanner.Text()

	ips, err := net.LookupIP(domain)
	if err != nil {
		fmt.Println("Gagal melakukan pencarian DNS:", err)
		return
	}

	fmt.Printf("Hasil IP untuk domain %s:\n", domain)
	for _, ip := range ips {
		fmt.Println("- ", ip.String())
	}
}

// Fitur 7: Reverse DNS Lookup
func runReverseDNS() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan alamat IP untuk Reverse Lookup: ")
	scanner.Scan()
	ipStr := scanner.Text()

	names, err := net.LookupAddr(ipStr)
	if err != nil {
		fmt.Println("Gagal mendeteksi PTR record/alamat asal:", err)
		return
	}

	fmt.Printf("Nama host yang terikat pada IP %s:\n", ipStr)
	for _, name := range names {
		fmt.Println("- ", name)
	}
}

// Fitur 9: Public IP Checker
func runPublicIPChecker() {
	fmt.Println("Mengambil IP Publik via api.ipify.org...")
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://api.ipify.org?format=json")
	if err != nil {
		fmt.Println("Gagal terhubung ke layanan eksternal:", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	fmt.Println("[+] IP Publik Anda saat ini:", result["ip"])
}

// Fitur 10: Local Interface List
func runLocalInterfaces() {
	interfaces, err := net.Interfaces()
	if err != nil {
		fmt.Println("Gagal membaca adapter lokal:", err)
		return
	}

	fmt.Println("\nDaftar Network Interface Aktif:")
	for _, iface := range interfaces {
		addrs, _ := iface.Addrs()
		if len(addrs) == 0 {
			continue
		}
		fmt.Printf("Interface: %s (MAC: %s)\n", iface.Name, iface.HardwareAddr)
		for _, addr := range addrs {
			fmt.Printf("  -> IP Address: %s\n", addr.String())
		}
	}
}

// Fitur 11 & 12 Sederhana: LAN Scanner (Ping/Port Probe Sweep)
func runLANScanner() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan base subnet IP (contoh '192.168.1.'): ")
	scanner.Scan()
	baseIP := scanner.Text()

	fmt.Println("Memindai host aktif di range .1 sampai .254 via port probe cepat (TCP 80, 443, 22, 135, 445)...")
	var wg sync.WaitGroup
	portsToCheck := []int{80, 443, 22, 135, 445}

	for i := 1; i <= 254; i++ {
		wg.Add(1)
		go func(hostNum int) {
			defer wg.Done()
			ip := fmt.Sprintf("%s%d", baseIP, hostNum)
			
			// Probe beberapa port umum untuk melihat apakah host merespon
			for _, port := range portsToCheck {
				conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", ip, port), 200*time.Millisecond)
				if err == nil {
					fmt.Printf("[Active Host] -> %s merespon pada port %d\n", ip, port)
					conn.Close()
					break
				}
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("Pemindaian LAN Selesai.")
}

// Fitur 13: Active Connection Monitor Sederhana
func runConnectionMonitor() {
	fmt.Println("Menampilkan socket lokal yang saat ini mendengarkan (Simulasi Netstat internal Go):")
	// Di Go murni tanpa library eksternal/CGO, info tabel koneksi OS global terbatas. 
	// Namun kita bisa mendemonstrasikan status dengan mencoba memetakan ketersediaan port lokal yang digunakan oleh aplikasi ini atau port standar.
	interfaces, _ := net.Interfaces()
	fmt.Println("Socket lokal terikat pada interface lokal berikut:")
	for _, iface := range interfaces {
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			if strings.Contains(addr.String(), "127.0.0.1") || strings.Contains(addr.String(), "::1") {
				fmt.Printf("[-] Loopback aktif: %s\n", addr.String())
			} else {
				fmt.Printf("[+] Established Interface IP: %s\n", addr.String())
			}
		}
	}
}

// ============================================================================
// --- Fitur 26 & 30: MULTI-USER TCP CHAT ROOM (SERVER & CLIENT) ---
// ============================================================================

type Client struct {
	conn net.Conn
	name string
}

var (
	allClients   = make(map[net.Conn]*Client)
	clientsMutex sync.Mutex
)

func runChatRoomMenu() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\n--- MULTIUSER CHAT ROOM ---")
	fmt.Println("1. Jalankan sebagai Server Hub Utama")
	fmt.Println("2. Masuk sebagai Client")
	fmt.Print("Pilih opsi (1/2): ")
	scanner.Scan()
	opt := scanner.Text()

	if opt == "1" {
		runChatRoomServer()
	} else if opt == "2" {
		runChatRoomClient()
	}
}

func runChatRoomServer() {
	ln, err := net.Listen("tcp", ":9999")
	if err != nil {
		fmt.Println("Gagal menjalankan server utama:", err)
		return
	}
	defer ln.Close()
	fmt.Println("[Server] Room Hub aktif di port 9999. Menunggu para client...")

	for {
		conn, err := ln.Accept()
		if err != nil {
			break
		}
		clientsMutex.Lock()
		client := &Client{conn: conn, name: conn.RemoteAddr().String()}
		allClients[conn] = client
		clientsMutex.Unlock()

		go handleChatRoomClient(client)
	}
}

func handleChatRoomClient(client *Client) {
	defer func() {
		client.conn.Close()
		clientsMutex.Lock()
		delete(allClients, client.conn)
		clientsMutex.Unlock()
		broadcastMessage(fmt.Sprintf("[Server] %s telah keluar dari obrolan.", client.name), nil)
	}()

	fmt.Fprintf(client.conn, "Selamat datang di Hub Chat Room! Gunakan perintah /name <nama> untuk mengubah nama, atau /list untuk melihat user aktif.\n")
	
	reader := bufio.NewReader(client.conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		msg = strings.TrimSpace(msg)

		if strings.HasPrefix(msg, "/") {
			// Fitur 30: Command Mode
			parts := strings.SplitN(msg, " ", 2)
			cmd := parts[0]
			switch cmd {
			case "/name":
				if len(parts) > 1 {
					oldName := client.name
					client.name = parts[1]
					broadcastMessage(fmt.Sprintf("[Server] %s merubah namanya menjadi %s", oldName, client.name), nil)
				} else {
					fmt.Fprintf(client.conn, "[Server] Penggunaan: /name <nama_baru>\n")
				}
			case "/list":
				clientsMutex.Lock()
				var names []string
				for _, c := range allClients {
					names = append(names, c.name)
				}
				clientsMutex.Unlock()
				fmt.Fprintf(client.conn, "[Server] Pengguna aktif: %s\n", strings.Join(names, ", "))
			case "/quit":
				return
			default:
				fmt.Fprintf(client.conn, "[Server] Perintah tidak dikenal.\n")
			}
		} else {
			// Kirim pesan biasa ke semua orang
			broadcastMessage(fmt.Sprintf("[%s]: %s", client.name, msg), client.conn)
		}
	}
}

func broadcastMessage(message string, sender net.Conn) {
	clientsMutex.Lock()
	defer clientsMutex.Unlock()
	payload := []byte(message + "\n")
	for conn := range allClients {
		if conn != sender {
			conn.Write(payload)
		}
	}
}

func runChatRoomClient() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan IP Hub Server: ")
	scanner.Scan()
	ip := scanner.Text()

	conn, err := net.Dial("tcp", ip+":9999")
	if err != nil {
		fmt.Println("Gagal terhubung ke Hub Room:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Berhasil masuk ke server chat room.")
	
	// Thread penerima pesan broadcast
	go func() {
		reader := bufio.NewReader(conn)
		for {
			msg, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("\nKoneksi ke room terputus.")
				return
			}
			fmt.Print(msg)
			fmt.Print("> ")
		}
	}()

	// Input local pengirim
	for scanner.Scan() {
		text := scanner.Text()
		fmt.Fprintf(conn, text+"\n")
		if text == "/quit" {
			break
		}
	}
}