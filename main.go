package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"time"
)

func probe(host string, port int, timeout time.Duration) bool {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

func main() {
	host := flag.String("host", "127.0.0.1", "target host")
	from := flag.Int("from", 1, "first port")
	to := flag.Int("to", 1024, "last port")
	workers := flag.Int("w", 200, "parallel workers")
	timeout := flag.Duration("t", 300*time.Millisecond, "per-port timeout")
	flag.Parse()

	if *to < *from {
		fmt.Fprintln(os.Stderr, "to must be >= from")
		os.Exit(2)
	}

	ports := make(chan int, *workers)
	open := make(chan int, *workers)
	done := make(chan struct{})

	var collected []int
	go func() {
		for p := range open {
			collected = append(collected, p)
		}
		close(done)
	}()

	for i := 0; i < *workers; i++ {
		go func() {
			for p := range ports {
				if probe(*host, p, *timeout) {
					open <- p
				}
			}
		}()
	}

	for p := *from; p <= *to; p++ {
		ports <- p
	}
	close(ports)
	close(open)
	<-done

	sort.Ints(collected)
	for _, p := range collected {
		fmt.Printf("%d open\n", p)
	}
}
