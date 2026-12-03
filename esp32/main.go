
package main

import (
    "image/color"
    "machine"
    "strconv"
    "time"

    "tinygo.org/x/drivers"
    "tinygo.org/x/drivers/st7789"
)

func main() {
    // Ideaspark ESP32 WROOM-32 SPI connections.
    spi := machine.SPI2

    err := spi.Configure(machine.SPIConfig{
        Frequency: 20_000_000,
        SCK:       machine.GPIO18,
        SDO:       machine.GPIO23,
        SDI:       machine.NoPin,
        Mode:      0,
    })
    if err != nil {
        panic(err)
    }

    // Initialize the ST7789 display.
    display := st7789.New(
        spi,
        machine.GPIO4,  // Reset
        machine.GPIO2,  // Data/Command
        machine.GPIO15, // Chip select
        machine.GPIO32, // Backlight
    )

    display.Configure(st7789.Config{
        Width:    170,
        Height:   320,
        Rotation: drivers.Rotation0,
    })

    // Draw four colour bands.
    display.FillScreen(color.RGBA{0, 0, 0, 255})

    display.FillRectangle(
        0, 0, 170, 80,
        color.RGBA{255, 0, 0, 255},
    )

    display.FillRectangle(
        0, 80, 170, 80,
        color.RGBA{0, 255, 0, 255},
    )

    display.FillRectangle(
        0, 160, 170, 80,
        color.RGBA{0, 0, 255, 255},
    )

    display.FillRectangle(
        0, 240, 170, 80,
        color.RGBA{255, 255, 0, 255},
    )

    uart := machine.UART0

    uart.Configure(machine.UARTConfig{
        BaudRate: 115200,
    })

    counter := 0

    for {
        msg := "Hello from ESP32! Counter: " +
            strconv.Itoa(counter) + "\r\n"

        uart.Write([]byte(msg))

        counter++
        time.Sleep(time.Second)
    }

}
