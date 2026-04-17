package main

import (
	"log"
	"time"

	"machine"
	"machine/usb/hid/keyboard"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	kb := keyboard.Port()
	_ = kb

	b1 := machine.WIO_KEY_A
	b1.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

	b2 := machine.WIO_KEY_B
	b2.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

	b3 := machine.WIO_KEY_C
	b3.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

	keys := []map[machine.Pin]keyboard.Keycode{
		{
			b1: keyboard.Key4,
			b2: keyboard.Key5,
			b3: 0,
		},
		{
			b1: keyboard.Key7,
			b2: keyboard.Key8,
			b3: 0,
		},
	}

	layer := 0
	for {
		for btn, key := range keys[layer] {
			if key == 0 {
				if !btn.Get() {
					layer = 1
				} else {
					layer = 0
				}
			} else {
				if !btn.Get() {
					kb.Down(key)
				} else {
					kb.Up(key)
				}
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
}
