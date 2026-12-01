package main

import (
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func main() {
	flag.Parse()
	var errorChannel = make(chan error, 1)
	var timeout <-chan time.Time
	delay := selectSpeed()
	amplitude := selectIntensity()

	stop := make(chan struct{})
	var wg sync.WaitGroup
	shutdown := func(message string, code int) {
		close(stop)
		wg.Wait()
		fmt.Println()
		fmt.Println(message)
		os.Exit(code)
	}

	// SIGTERM is sent when the console window is closed.
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	wg.Add(1)
	go effect(stop, &wg, delay, amplitude, errorChannel)

	if *exitTime > 0 {
		timeout = time.After(time.Duration(*exitTime) * time.Second)
	}

	printHelp()

	start := time.Now()
	lastShown := time.Duration(-1)

	for {
		select {
		case err := <-errorChannel:
			if err != nil {
				shutdown(err.Error(), 1)
			}
		case <-timeout:
			shutdown("Time limit reached. Closing...", 0)
		case sig := <-interrupt:
			if sig == syscall.SIGTERM {
				shutdown("Console closed. Closing...", 0)
			}
			shutdown("Ctrl+C pressed. Closing...", 0)
		default:
			if isEscape() && !*noEscape {
				shutdown("Escape pressed. Closing...", 0)
			}
		}

		if elapsed := time.Since(start).Truncate(time.Second); elapsed != lastShown {
			lastShown = elapsed
			fmt.Printf("\rRunning time: %s", formatDuration(elapsed))
		}

		time.Sleep(60 * time.Millisecond)
	}
}

func printHelp() {
	if *noEscape {
		fmt.Println("Press Ctrl+C to stop the effect and close the program.")
	} else {
		fmt.Println("Press Escape or Ctrl+C to stop the effect and close the program.")
	}
	if *exitTime > 0 {
		fmt.Printf("The effect will stop automatically after %s.\n", formatDuration(time.Duration(*exitTime)*time.Second))
	}
}

func formatDuration(d time.Duration) string {
	total := int(d / time.Second)
	return fmt.Sprintf("%02d:%02d:%02d", total/3600, total%3600/60, total%60)
}

func effect(stop <-chan struct{}, g *sync.WaitGroup, delay time.Duration, amplitude float32, errChannel chan<- error) {
	defer g.Done()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	_, _, err := MagInitialize.Call()
	if !errors.Is(err, windows.ERROR_SUCCESS) {
		errChannel <- fmt.Errorf("MagInitialize call error: %s", err)
		return
	}

	defer MagUninitialize.Call()

	fromOffsets := randomOffsets(amplitude)
	toOffsets := randomOffsets(amplitude)
	transitionStep := 0

	for {
		var offsets [3]float32
		if *transition {
			offsets = interpolateOffsets(fromOffsets, toOffsets, float32(transitionStep)/transitionSteps)
			transitionStep++
			if transitionStep > transitionSteps {
				fromOffsets = toOffsets
				toOffsets = randomOffsets(amplitude)
				transitionStep = 0
			}
		} else {
			offsets = randomOffsets(amplitude)
		}

		colorEffect := MAGCOLOREFFECT{
			Transform: [5][5]float32{
				{1, 0, 0, 0, 0},
				{0, 1, 0, 0, 0},
				{0, 0, 1, 0, 0},
				{0, 0, 0, 1, 0},
				{0, 0, 0, 0, 1},
			},
		}

		for i := 0; i < 3; i++ {
			colorEffect.Transform[4][i] = offsets[i]
		}

		_, _, err := MagSetFullscreenColorEffect.Call(uintptr(unsafe.Pointer(&colorEffect)))
		if !errors.Is(err, windows.ERROR_SUCCESS) && !errors.Is(err, windows.ERROR_NOT_READY) {
			errChannel <- fmt.Errorf("MagSetFullscreenColorEffect call error: %s", err)
			return
		}

		select {
		case <-stop:
			return
		case <-time.After(delay):
		}
	}
}

func randomOffsets(amplitude float32) [3]float32 {
	var offsets [3]float32
	for i := range offsets {
		offsets[i] = (rand.Float32()*0.05 - 0.035) * amplitude
	}
	return offsets
}

func interpolateOffsets(from, to [3]float32, progress float32) [3]float32 {
	var result [3]float32
	for i := range result {
		result[i] = from[i] + (to[i]-from[i])*progress
	}
	return result
}

func isEscape() bool {
	ret, _, _ := GetAsyncKeyState.Call(uintptr(VK_ESCAPE))
	return int16(ret) < 0
}

func selectSpeed() time.Duration {
	if *speed == "ultra" && !*transition {
		fmt.Println("Speed \"ultra\" requires -transition. Using normal speed.")
		return speeds["normal"]
	}
	if delay, ok := speeds[*speed]; ok {
		return delay
	}
	fmt.Printf("Invalid speed %q (expected slower/slow/normal/fast/fastest/ultra). Using normal speed.\n", *speed)
	return speeds["normal"]
}

func selectIntensity() float32 {
	if amplitude, ok := intensities[*intensity]; ok {
		return amplitude
	}
	fmt.Printf("Invalid intensity %q (expected low/normal/high). Using normal intensity.\n", *intensity)
	return intensities["normal"]
}
