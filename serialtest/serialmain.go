package main

import (
    "fmt"
    "log"
    "time"

    "github.com/tarm/serial"
)

func main() {
    c := &serial.Config{
        Name: "/dev/ttyUSB0",
        Baud: 9600,
        ReadTimeout: time.Second * 2,
    }

    s, err := serial.OpenPort(c)
    if err != nil {
        log.Fatal(err)
    }
    defer s.Close()

    fmt.Println("✅ Serial port opened successfully")

    msg := "Hello RS232!\r\n"
    _, err = s.Write([]byte(msg))
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("📤 Sent:", msg)

    buf := make([]byte, 128)
    n, err := s.Read(buf)
    if err != nil {
        log.Println("⚠️ Read error:", err)
    } else if n > 0 {
        fmt.Printf("📥 Received (%d bytes): %s\n", n, string(buf[:n]))
    } else {
        fmt.Println("⏱️ No response (timeout).")
    }
}
