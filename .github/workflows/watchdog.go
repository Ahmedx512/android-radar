package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Watchdog: يقفل المحرك لو عدّى المدة المحددة (بالدقايق) في RADAR_MAX_MINUTES.
// بيشتغل بس لما المتغير ده يكون موجود، فمش بيأثر على التشغيل المحلي ولا على go test.
func init() {
	v := os.Getenv("RADAR_MAX_MINUTES")
	if v == "" {
		return
	}
	mins, err := strconv.Atoi(v)
	if err != nil || mins <= 0 {
		return
	}
	go func() {
		time.Sleep(time.Duration(mins) * time.Minute)
		fmt.Fprintf(os.Stderr, "WATCHDOG: engine exceeded %d minutes (likely GitHub API rate-limit wait or hung request). Exiting.\n", mins)
		os.Exit(3)
	}()
}

