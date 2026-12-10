package main

import (
	"fmt"
	"log"
	"syscall"
	"time"
)

// main defines Entry point
func main() {
	fmt.Printf("cron-app, %v\n", time.Now())

	// 1. pull cluster internal clocks to synchronize with
	// 2. schedule cron job on the host
}

// get disk info?? into system pkg
func Void() {
	var stat syscall.Statfs_t

	path := "/"
	err := syscall.Statfs(path, &stat)
	if err != nil {
		log.Fatalf("Err while getting disk info, %v", err)
	}
}

// into cluster pkg
func Liveness_Probe() {
	// return
}

// into etcd pkg
func Connect_ETCD() {
	// return
}

// into etcd pkg
func Read_ETCD() {
	// return
}
