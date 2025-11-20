package ren

import (
    "fmt"
    "io"
    "log"
    "time"
    "bufio"
    "os"
  
    "strings"
    "github.com/pkg/sftp"
    "golang.org/x/crypto/ssh"
)

// --- CONFIGURATION ---
const (
    pcIP               = "192.168.1.29"
    pcPort             = 22
    pcUsername         = "lavanya_nimblemachin"
    pcPassword         = "Lavanya@2025#"
    remoteFilePathOnPC = "C:/Users/lavanya_nimblemachin/Downloads/mani.txt"
    refreshInterval    = 5 * time.Second // check every 5s
)

// LatestContent holds the most recent version of mani.txt
var LatestContent string

// ReadRemoteFile reads file once (on demand)
func ReadRemoteFile() (string, error) {
    sshConfig := &ssh.ClientConfig{
        User:            pcUsername,
        Auth:            []ssh.AuthMethod{ssh.Password(pcPassword)},
        HostKeyCallback: ssh.InsecureIgnoreHostKey(),
    }

    addr := fmt.Sprintf("%s:%d", pcIP, pcPort)
    sshConn, err := ssh.Dial("tcp", addr, sshConfig)
    if err != nil {
        return "", fmt.Errorf("failed to connect to PC: %w", err)
    }
    defer sshConn.Close()

    sftpClient, err := sftp.NewClient(sshConn)
    if err != nil {
        return "", fmt.Errorf("failed to create SFTP client: %w", err)
    }
    defer sftpClient.Close()

    remoteFile, err := sftpClient.Open(remoteFilePathOnPC)
    if err != nil {
        return "", fmt.Errorf("failed to open remote file: %w", err)
    }
    defer remoteFile.Close()

    content, err := io.ReadAll(remoteFile)
    if err != nil {
        return "", fmt.Errorf("failed to read remote file: %w", err)
    }

    return string(content), nil
}

// StartMonitor runs in background, refreshes LatestContent periodically
func StartMonitor() {
    go func() {
        for {
            content, err := ReadRemoteFile()
            if err != nil {
                log.Println("⚠️ Error reading mani.txt from PC:", err)
            } else {
                if content != LatestContent { // detect change
                    log.Println("🔄 mani.txt updated on PC, refreshing on Pi")
                    LatestContent = content

                 
                    // Update local G-code files
                    err := WriteLatestToGmCodes("FILES") // put your local G-code file name
                    if err != nil {
                        log.Println("⚠️ Failed to update G-code file:", err)
                    } else {
                        log.Println("✅ Local G-code file updated with latest A- value")
                    }

                }
            }
            time.Sleep(refreshInterval)
        }
    }()
}

// WriteLatestToGmCodes updates a local G-code file with LatestContent
func WriteLatestToGmCodes(localFileName string) error {
    if LatestContent == "" {
        return fmt.Errorf("LatestContent is empty")
    }

    // Extract the numeric value from LatestContent (assuming mani.txt only contains numbers)
    newValue := strings.TrimSpace(LatestContent) // e.g. "40" or "60"
    if newValue == "" {
        return fmt.Errorf("mani.txt content is empty or invalid")
    }

    // Build the replacement line: "A" + value
    aLine := "A" + newValue +";"

    // Open the local file in gm_codes
    localFilePath := "/home/pi/gosrc/src/EtherCAT/gm_codes/FILES"
    file, err := os.Open(localFilePath)
    if err != nil {
        return fmt.Errorf("failed to open local file: %w", err)
    }
    defer file.Close()

    // Read all lines
    scanner := bufio.NewScanner(file)
    var updatedLines []string
    for scanner.Scan() {
        line := scanner.Text()
        if strings.HasPrefix(line, "A") {
            line = aLine // replace only the A line
        }
        updatedLines = append(updatedLines, line)
    }
    if err := scanner.Err(); err != nil {
        return fmt.Errorf("error reading local file: %w", err)
    }

    // Write back updated lines
    outFile, err := os.Create(localFilePath)
    if err != nil {
        return fmt.Errorf("failed to write local file: %w", err)
    }
    defer outFile.Close()

    for _, line := range updatedLines {
        _, _ = fmt.Fprintln(outFile, line)
    }

    return nil
}

