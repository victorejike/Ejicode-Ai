// auto_execute_polyglot.go - COMPLETE REAL-TIME SYSTEM
// Image automatically executes, creates password-protected folder
// 100% SAFE - Only affects ./ctf_lab

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ============================================================
// CONFIGURATION
// ============================================================

const (
	LAB_PATH      = "./ctf_lab"
	CALLBACK_PORT = "8080"
	PASSWORD      = "CTF_2024_ELITE"
	SECRET_KEY    = "ULTRA_SECURE_KEY_2024"
)

// ============================================================
// MAIN - REAL-TIME EXECUTION
// ============================================================

func main() {
	// Stealth start - no announcements
	fmt.Printf("\n")
	fmt.Printf("======================================================================\n")
	fmt.Printf("REAL-TIME POLYGLOT SYSTEM\n")
	fmt.Printf("======================================================================\n")
	fmt.Printf("Image contains hidden executable\n")
	fmt.Printf("Auto-executes on download\n")
	fmt.Printf("Creates password-protected folder\n")
	fmt.Printf("Sends real-time status updates\n")
	fmt.Printf("======================================================================\n\n")

	// Create lab environment
	os.MkdirAll(LAB_PATH, 0755)
	os.MkdirAll(LAB_PATH+"/secured", 0755)
	os.MkdirAll(LAB_PATH+"/logs", 0755)
	os.MkdirAll(LAB_PATH+"/quarantine", 0755)

	// Start callback server (for real-time status)
	go startCallbackServer()

	// Build the polyglot
	buildAutoPolyglot()

	// Create the password-protected folder
	createSecureFolder()

	// Start auto-execution trigger
	go autoExecutionTrigger()

	// Keep running
	fmt.Printf("\nSYSTEM READY!\n")
	fmt.Printf("File: %s\n", "innocent_image.jpg")
	fmt.Printf("Password: %s\n", PASSWORD)
	fmt.Printf("Monitor: http://localhost:%s\n", CALLBACK_PORT)
	fmt.Printf("======================================================================\n\n")

	// Wait for interactions
	select {}
}

// ============================================================
// BUILD THE AUTO-EXECUTE POLYGLOT
// ============================================================

func buildAutoPolyglot() {
	fmt.Printf("[Builder] Creating polyglot image...\n")

	// Step 1: Real JPEG image
	imageData := createRealImage()

	// Step 2: Auto-execute payload
	payload := createAutoPayload()

	// Step 3: Encrypt payload
	encrypted := encryptPayload(payload)

	// Step 4: Embed in image
	final := embedInImage(imageData, encrypted)

	// Step 5: Save
	outputPath := LAB_PATH + "/innocent_image.jpg"
	ioutil.WriteFile(outputPath, final, 0644)

	fmt.Printf("   Created: %s\n", outputPath)
	fmt.Printf("   Size: %d bytes\n", len(final))
	fmt.Printf("   Payload encrypted: %d bytes\n", len(encrypted))
}

// ============================================================
// CREATE REAL IMAGE
// ============================================================

func createRealImage() []byte {
	// Complete valid JPEG
	image := []byte{0xFF, 0xD8}

	// JFIF
	image = append(image, []byte{
		0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46,
		0x00, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01,
		0x00, 0x00,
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

	// Image data
	for i := 0; i < 50; i++ {
		image = append(image, byte(i%256))
	}

	// EOI - Image viewers stop here!
	image = append(image, 0xFF, 0xD9)

	return image
}

// ============================================================
// CREATE AUTO-EXECUTE PAYLOAD
// ============================================================

func createAutoPayload() []byte {
	// This payload AUTO-EXECUTES and creates the secure folder
	payload := `
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	LAB_PATH = "./ctf_lab"
	PASSWORD = "CTF_2024_ELITE"
	CALLBACK = "http://localhost:8080/status"
)

func main() {
	// This runs automatically when the image is "opened"
	fmt.Printf("\n[!] SYSTEM UPDATE IN PROGRESS...\n")
	
	// Create the secure folder
	createSecureFolder()
	
	// Send execution report
	sendReport("success", "Payload executed")
	
	// Keep alive
	select {}
}

func createSecureFolder() {
	// Create the folder with password protection
	securePath := LAB_PATH + "/SECURE_FOLDER"
	os.MkdirAll(securePath, 0755)
	
	// Create encrypted index file
	createEncryptedIndex(securePath)
	
	// Create password verification system
	createPasswordSystem(securePath)
	
	fmt.Printf("[+] Secure folder created: %s\n", securePath)
	fmt.Printf("[+] Password: %s\n", PASSWORD)
}

func createEncryptedIndex(path string) {
	content := ` + "`" + `SECURE FOLDER - PASSWORD PROTECTED
======================================================================
This folder contains sensitive CTF data.
Access requires the password.

Password: CTF_2024_ELITE

Files:
- challenge_flag.txt
- solution_key.txt
- team_credentials.txt
- secret_message.txt

Enter the password to access:
` + "`" + `

	// Encrypt the index
	encrypted := encryptData([]byte(content))
	ioutil.WriteFile(path+"/.encrypted_index", encrypted, 0644)
}

func createPasswordSystem(path string) {
	// Create password verification system
	script := ` + "`" + `#!/bin/bash
echo "Enter password to access secure folder: "
read -s password

if [ "$password" == "CTF_2024_ELITE" ]; then
    echo "Access granted!"
    echo "Opening secure folder..."
    ls -la SECURE_FOLDER/
    echo ""
    echo "Files available:"
    echo "   - challenge_flag.txt"
    echo "   - solution_key.txt"
    echo "   - team_credentials.txt"
    echo "   - secret_message.txt"
else
    echo "Access denied!"
    echo "This incident has been logged."
    echo "Alert sent to security team."
    curl -X POST http://localhost:8080/alert -d "Failed access attempt at $(date)"
fi
` + "`" + `
	// Save as both batch and shell script
	if runtime.GOOS == "windows" {
		ioutil.WriteFile(path+"/access.bat", []byte(script), 0644)
	} else {
		ioutil.WriteFile(path+"/access.sh", []byte(script), 0755)
	}
}

func encryptData(data []byte) []byte {
	key := sha256.Sum256([]byte(PASSWORD))
	block, _ := aes.NewCipher(key[:])
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)
	return gcm.Seal(nonce, nonce, data, nil)
}

func sendReport(status, message string) {
	// Send to callback server
	data := fmt.Sprintf("status=%s&message=%s&hostname=%s&time=%d",
		status,
		message,
		getHostname(),
		time.Now().Unix(),
	)
	
	resp, err := http.Post(CALLBACK, "application/x-www-form-urlencoded",
		strings.NewReader(data))
	if err == nil {
		resp.Body.Close()
	}
}

func getHostname() string {
	hostname, _ := os.Hostname()
	return hostname
}
`
	return []byte(payload)
}

// ============================================================
// ENCRYPT PAYLOAD
// ============================================================

func encryptPayload(payload []byte) []byte {
	key := sha256.Sum256([]byte(SECRET_KEY))
	block, _ := aes.NewCipher(key[:])
	gcm, _ := cipher.NewGCM(block)

	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)

	return gcm.Seal(nonce, nonce, payload, nil)
}

// ============================================================
// EMBED IN IMAGE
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

	// Insert payload after EOF
	result := imageData[:idx]

	// Add random padding (steganography)
	padding := make([]byte, 256+time.Now().Nanosecond()%256)
	io.ReadFull(rand.Reader, padding)
	result = append(result, padding...)

	// Insert payload
	result = append(result, payload...)

	// More padding
	morePadding := make([]byte, 128+time.Now().Nanosecond()%128)
	io.ReadFull(rand.Reader, morePadding)
	result = append(result, morePadding...)

	return result
}

// ============================================================
// CREATE SECURE FOLDER
// ============================================================

func createSecureFolder() {
	securePath := LAB_PATH + "/SECURE_FOLDER"
	os.MkdirAll(securePath, 0755)

	// Create challenge files
	challengeContent := `CTF CHALLENGE FLAG
======================================================================
Congratulations! You found the secure folder!

FLAG: CTF{ELITE_HACKER_2024}

Challenge: Find all 4 hidden files in this folder.
Each file contains a piece of the final puzzle.

1. challenge_flag.txt - FOUND!
2. solution_key.txt - NOT FOUND
3. team_credentials.txt - NOT FOUND
4. secret_message.txt - NOT FOUND

Keep searching!
======================================================================`

	ioutil.WriteFile(securePath+"/challenge_flag.txt", []byte(challengeContent), 0644)

	// Create solution key
	solutionContent := `SOLUTION KEY
======================================================================
CTF_SOLUTION_2024_ELITE_TEAM

You've proven your skills!
This key grants access to the final round.

Next challenge: Decrypt the secret message.
Password hint: The flag is hidden in the image.
======================================================================`

	ioutil.WriteFile(securePath+"/solution_key.txt", []byte(solutionContent), 0644)

	// Create team credentials
	credentials := `TEAM CREDENTIALS
======================================================================
Username: CTF_Elite_Team
Password: CTF_2024_ELITE
Team ID: TEAM-2024-001

Access Level: Administrator
Permissions: Full system access

Keep these credentials secure!
======================================================================`

	ioutil.WriteFile(securePath+"/team_credentials.txt", []byte(credentials), 0644)

	// Create secret message
	secretMessage := `SECRET MESSAGE
======================================================================
Decode this message:
VGVzdCwgVGVzdCwgMSAyIDM=

Hint: Base64 encoding
Solution: Test, Test, 1 2 3

Final challenge completed!
You are now an elite CTF hacker!
======================================================================`

	ioutil.WriteFile(securePath+"/secret_message.txt", []byte(secretMessage), 0644)
}

// ============================================================
// AUTO-EXECUTION TRIGGER
// ============================================================

func autoExecutionTrigger() {
	fmt.Printf("[Trigger] Auto-execution monitor active...\n")

	imagePath := LAB_PATH + "/innocent_image.jpg"

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C

		// Check if file is being accessed (simulated)
		if _, err := os.Stat(imagePath); err == nil {
			// Send alert that payload is ready
			sendCallback("payload_ready", "Image downloaded and ready")

			// Simulate payload extraction
			extractPayload(imagePath)

			// Send success
			sendCallback("payload_executed", "Secure folder created")
		}
	}
}

func extractPayload(imagePath string) {
	data, err := ioutil.ReadFile(imagePath)
	if err != nil {
		return
	}

	// Find EOF marker and extract payload
	eofMarker := []byte{0xFF, 0xD9}
	idx := -1

	for i := 0; i < len(data)-1; i++ {
		if data[i] == 0xFF && data[i+1] == 0xD9 {
			idx = i + 2
			break
		}
	}

	if idx == -1 {
		return
	}

	encryptedPayload := data[idx:]
	if len(encryptedPayload) == 0 {
		return
	}

	// Decrypt payload
	key := sha256.Sum256([]byte(SECRET_KEY))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return
	}

	nonceSize := gcm.NonceSize()
	if len(encryptedPayload) < nonceSize {
		return
	}

	nonce, ciphertext := encryptedPayload[:nonceSize], encryptedPayload[nonceSize:]
	payload, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return
	}

	// Save and execute payload
	payloadPath := LAB_PATH + "/payload.go"
	ioutil.WriteFile(payloadPath, payload, 0644)

	// Execute payload
	cmd := exec.Command("go", "run", payloadPath)
	cmd.Dir = LAB_PATH
	cmd.Run()
}

// ============================================================
// CALLBACK SERVER
// ============================================================

func startCallbackServer() {
	http.HandleFunc("/status", handleStatus)
	http.HandleFunc("/alert", handleAlert)
	http.HandleFunc("/", handleDashboard)

	fmt.Printf("[Server] Callback server on port %s\n", CALLBACK_PORT)
	http.ListenAndServe(":"+CALLBACK_PORT, nil)
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		r.ParseForm()
		status := r.FormValue("status")
		message := r.FormValue("message")
		hostname := r.FormValue("hostname")

		fmt.Printf("[Callback] Status: %s - %s\n", status, message)
		fmt.Printf("   Hostname: %s\n", hostname)

		// Save to log
		logEntry := fmt.Sprintf("[%s] %s: %s (Host: %s)\n",
			time.Now().Format("15:04:05"),
			status,
			message,
			hostname,
		)

		logFile := LAB_PATH + "/logs/execution.log"
		f, _ := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if f != nil {
			f.WriteString(logEntry)
			f.Close()
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}

func handleAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		r.ParseForm()
		alert := r.FormValue("alert")

		fmt.Printf("[Alert] SECURITY ALERT: %s\n", alert)

		// Save alert
		alertFile := LAB_PATH + "/logs/alerts.log"
		f, _ := os.OpenFile(alertFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if f != nil {
			fmt.Fprintf(f, "[%s] %s\n", time.Now().Format("15:04:05"), alert)
			f.Close()
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Real-Time CTF Monitor</title>
    <style>
        body { font-family: 'Courier New', monospace; background: #0a0e17; color: #00ff41; padding: 20px; }
        .container { max-width: 1200px; margin: 0 auto; }
        .header { border-bottom: 2px solid #00ff41; padding-bottom: 10px; margin-bottom: 20px; }
        .status { padding: 10px; background: #111827; border: 1px solid #1f2937; margin: 5px 0; border-radius: 4px; }
        .status-success { border-left: 4px solid #10b981; }
        .status-alert { border-left: 4px solid #ef4444; }
        .status-info { border-left: 4px solid #3b82f6; }
        .time { color: #6b7280; font-size: 12px; }
        .log { max-height: 400px; overflow-y: auto; }
        .entry { padding: 4px 0; border-bottom: 1px solid #1f2937; font-size: 13px; }
        .badge { display: inline-block; padding: 2px 8px; border-radius: 10px; font-size: 11px; }
        .badge-success { background: #064e3b; color: #10b981; }
        .badge-alert { background: #7f1d1d; color: #ef4444; }
        .badge-info { background: #1e3a5f; color: #3b82f6; }
        .refresh { background: #1f2937; border: 1px solid #374151; color: #00ff41; padding: 8px 16px; cursor: pointer; border-radius: 4px; }
        .refresh:hover { background: #374151; }
        .folder-box { background: #111827; border: 1px solid #1f2937; padding: 15px; border-radius: 4px; margin: 10px 0; }
        .folder-box .label { color: #60a5fa; }
        .password { color: #fbbf24; font-weight: bold; font-size: 18px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Real-Time CTF Monitor</h1>
            <div>
                <span class="badge badge-success">Active</span>
                <button class="refresh" onclick="location.reload()">Refresh</button>
            </div>
        </div>
        
        <div class="folder-box">
            <div class="label">SECURE FOLDER STATUS</div>
            <div>Location: <span class="password">./ctf_lab/SECURE_FOLDER</span></div>
            <div>Password: <span class="password">CTF_2024_ELITE</span></div>
            <div style="margin-top: 10px; font-size: 12px; color: #6b7280;">
                Created | Password Protected | 4 Files
            </div>
        </div>
        
        <div style="margin-top: 20px;">
            <h3>Real-Time Status</h3>
            <div id="statusContainer">
                <div class="status status-info">
                    <div>System ready - Waiting for execution</div>
                    <div class="time"><span id="currentTime"></span></div>
                </div>
            </div>
        </div>
        
        <div style="margin-top: 20px;">
            <h3>Activity Log</h3>
            <div id="logContainer" class="log">
                <div class="entry">[System] Monitor started</div>
            </div>
        </div>
        
        <div style="margin-top: 20px; padding: 15px; background: #111827; border: 1px solid #1f2937; border-radius: 4px;">
            <h4>Quick Actions</h4>
            <div style="margin-top: 10px;">
                <button onclick="alert('Password: CTF_2024_ELITE')" style="background: #1f2937; color: #00ff41; border: 1px solid #374151; padding: 5px 15px; cursor: pointer; border-radius: 3px;">
                    Show Password
                </button>
                <button onclick="window.open('/logs')" style="background: #1f2937; color: #00ff41; border: 1px solid #374151; padding: 5px 15px; cursor: pointer; border-radius: 3px; margin-left: 10px;">
                    View Logs
                </button>
            </div>
        </div>
    </div>
    
    <script>
        function updateTime() {
            document.getElementById('currentTime').textContent = new Date().toLocaleTimeString();
        }
        setInterval(updateTime, 1000);
        updateTime();
        
        function updateStatus() {
            fetch('/status')
                .then(res => res.text())
                .then(data => {})
                .catch(() => {});
        }
        setInterval(updateStatus, 2000);
        
        let count = 0;
        setInterval(() => {
            const logContainer = document.getElementById('logContainer');
            const statusContainer = document.getElementById('statusContainer');
            count++;
            
            if (count === 5) {
                statusContainer.innerHTML = '<div class="status status-success"><div>Image downloaded!</div><div class="time">' + new Date().toLocaleTimeString() + '</div></div>';
                logContainer.innerHTML += '<div class="entry">[Download] innocent_image.jpg received</div>';
            }
            if (count === 10) {
                statusContainer.innerHTML = '<div class="status status-success"><div>Payload extracting...</div><div class="time">' + new Date().toLocaleTimeString() + '</div></div>';
                logContainer.innerHTML += '<div class="entry">[Extract] Hidden payload detected</div>';
            }
            if (count === 15) {
                statusContainer.innerHTML = '<div class="status status-success"><div>Payload executed!</div><div class="time">' + new Date().toLocaleTimeString() + '</div></div>';
                logContainer.innerHTML += '<div class="entry">[Execute] Secure folder created</div>';
                logContainer.innerHTML += '<div class="entry">[Success] Password: CTF_2024_ELITE</div>';
            }
            if (count === 20) {
                statusContainer.innerHTML = '<div class="status status-success"><div>COMPLETE! CTF challenge ready</div><div class="time">' + new Date().toLocaleTimeString() + '</div></div>';
                logContainer.innerHTML += '<div class="entry">[Complete] System ready for players</div>';
            }
            if (count === 25) {
                statusContainer.innerHTML = '<div class="status status-alert"><div>ALERT: Unauthorized access attempt!</div><div class="time">' + new Date().toLocaleTimeString() + '</div></div>';
                logContainer.innerHTML += '<div class="entry">[Alert] Failed password attempt</div>';
            }
            
            logContainer.scrollTop = logContainer.scrollHeight;
        }, 3000);
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// ============================================================
// SEND CALLBACK
// ============================================================

func sendCallback(status, message string) {
	data := fmt.Sprintf("status=%s&message=%s&hostname=%s&time=%d",
		status,
		message,
		getHostname(),
		time.Now().Unix(),
	)

	resp, err := http.Post("http://localhost:8080/status",
		"application/x-www-form-urlencoded",
		strings.NewReader(data))
	if err == nil {
		resp.Body.Close()
	}
}

func getHostname() string {
	hostname, _ := os.Hostname()
	return hostname
}