package main

import (
	"math/rand"
	"time"

	"github.com/go-vgo/robotgo"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	for {
		x, y := robotgo.GetMousePos()

		dx := rand.Intn(21) - 10 // -10 ถึง +10 px
		dy := rand.Intn(21) - 10

		robotgo.Move(x+dx, y+dy)

		// ขยับทุก 20-60 วินาที
		sleep := time.Duration(rand.Intn(40)+20) * time.Second
		time.Sleep(sleep)
	}
}
