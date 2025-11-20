package main

import (
    "fmt"
    "time"

    "github.com/warthog618/go-gpiocdev"
)

func main() {
    chip, _ := gpiocdev.NewChip("gpiochip0")
    defer chip.Close()
    line, err := chip.RequestLine(17, gpiocdev.AsInput)
    if err != nil {
        fmt.Println("request error:", err)
        return
    }
    defer line.Close()

    for {
        v, _ := line.Value()
        fmt.Println(time.Now().Format("15:04:05.000"), v)
        time.Sleep(50 * time.Millisecond)
    }
}