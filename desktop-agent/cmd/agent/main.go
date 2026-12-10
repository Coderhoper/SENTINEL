package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"github.com/coderhoper/sentinel/desktop-agent/internal/identity"
	"github.com/coderhoper/sentinel/desktop-agent/internal/heartbeat"
	"github.com/coderhoper/sentinel/desktop-agent/internal/pairing"
)

func main() {
	showVersion := flag.Bool("version", false, "print agent version")
	pairDevice := flag.Bool("pair", false, "start first-time device pairing")
	runAgent := flag.Bool("run", false, "run the paired agent and send signed heartbeats")
	apiURL := flag.String("api-url", "", "Sentinel API base URL (HTTPS required outside localhost)")
	deviceName := flag.String("device-name", "", "friendly name for this device")
	flag.Parse()

	if *showVersion {
		fmt.Printf("Sentinel Agent dev (%s/%s)\n", runtime.GOOS, runtime.GOARCH)
		return
	}
	if !*pairDevice {
		fmt.Println("Sentinel Agent foundation")
		fmt.Println("Use --pair --api-url https://your-api.example to enroll this device.")
		return
	}
	if *apiURL == "" {
		fmt.Fprintln(os.Stderr, "--api-url is required with --pair")
		os.Exit(2)
	}

	name := strings.TrimSpace(*deviceName)
	if name == "" {
		name, _ = os.Hostname()
	}
	platform := runtime.GOOS
	if platform == "linux" {
		platform = "ubuntu"
	}
	if platform != "windows" && platform != "ubuntu" {
		fmt.Fprintln(os.Stderr, "Sentinel currently supports Windows and Ubuntu agents only")
		os.Exit(2)
	}

	deviceIdentity, err := identity.LoadOrCreate()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	client, err := pairing.NewClient(*apiURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Println("Starting secure device pairing. Approve this device in the Sentinel phone app.")
	deviceID, err := client.Pair(ctx, name, platform, deviceIdentity, func(code string, sessionID string) {
		fmt.Printf("Pairing session ID: %s\n", sessionID)
		fmt.Printf("Pairing code: %s\n", code)
		fmt.Println("This code expires in five minutes. Do not share it with anyone.")
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Pairing failed:", err)
		os.Exit(1)
	}
	if err := identity.SaveDeviceID(deviceID); err != nil {
		fmt.Fprintln(os.Stderr, "Device was paired, but its ID could not be stored in the OS credential store:", err)
		os.Exit(1)
	}
	fmt.Println("Device successfully paired. Its private identity remains in the OS credential store.")\n\tfmt.Println("Start live status reporting with: sentinel-agent --run --api-url "+*apiURL)
}
