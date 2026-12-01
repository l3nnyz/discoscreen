package main

import (
	"flag"
	"time"
)

type MAGCOLOREFFECT struct {
	Transform [5][5]float32
}

const VK_ESCAPE = 0x1B

var exitTime = flag.Int("exittime", 0, "The effect will automatically stop after this duration (in seconds)")
var noEscape = flag.Bool("noescape", false, "Prevent stopping the effect via the Escape key")
var speed = flag.String("speed", "normal", "Set speed of the effect (slower/slow/normal/fast/fastest/ultra, ultra requires -transition)")
var transition = flag.Bool("transition", false, "Smoothly fade between colors instead of random jumps")
var intensity = flag.String("intensity", "normal", "Set color strength of the effect (low/normal/high)")

const transitionSteps = 10

var intensities = map[string]float32{
	"low":    0.5,
	"normal": 1,
	"high":   2,
}

var speeds = map[string]time.Duration{
	"slower":  1800 * time.Millisecond,
	"slow":    1200 * time.Millisecond,
	"normal":  1000 * time.Millisecond,
	"fast":    700 * time.Millisecond,
	"fastest": 500 * time.Millisecond,
	"ultra":   100 * time.Millisecond,
}
