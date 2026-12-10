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

	"github.com/coderhoper/sentinel/desktop-agent/internal/heartbeat"
	"github.com/coderhoper/sentinel/desktop-agent/internal/identity"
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
	if *pairDevice && *runAgent {
		fmt.Fprintln(os.Stderr, "choose either --pair or --run, not both")
		os.Exit(2)
	}
	if !*pairDevice && !*runAgent {
		fmt.Println("Sentinel Agent")
		fmt.Println("Pair a device: sentinel-agent --pair --api-url https://your-api.example")
		fmt.Println("Run a paired device: sentinel-agent --run --api-url https://your-api.example")
		return
	}
	if *apiURL == "" {
		fmt.Fprintln(os.Stderr, "--api-url is required with --pair or --run")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *runAgent {
		deviceIdentity, err := identity.LoadExisting()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		deviceID, err := identity.LoadDeviceID()
		if err != nil || deviceID == "" {
			fmt.Fprintln(os.Stderr, "paired device ID is missing from the OS credential store; pair this device first")
			os.Exit(1)
		}
		client, err := heartbeat.NewClient(*apiURL)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if err := client.Run(ctx, deviceID, deviceIdentity); err != nil && err != context.Canceled {
			fmt.Fprintln(os.Stderr, "agent stopped:", err)
			os.Exit(1)
		}
		return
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
	fmt.Println("Device successfully paired. Its private identity remains in the OS credential store.")
	fmt.Printf("Start live status reporting with: sentinel-agent --run --api-url %s\n", *apiURL)
}
