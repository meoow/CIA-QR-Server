package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"
)

func usableIPv4(ip net.IP) bool {
	return ip != nil &&
		ip.To4() != nil &&
		ip.IsGlobalUnicast() &&
		!ip.IsLoopback() &&
		!ip.IsLinkLocalUnicast()
}

func detectLANIP(override string) (string, error) {
	if override != "" {
		ip := net.ParseIP(override)

		if !usableIPv4(ip) {
			return "", errors.New(
				"invalid LAN IPv4 address: " + override,
			)
		}

		return ip.To4().String(), nil
	}

	targets := []string{
		"8.8.8.8:80",
		"1.1.1.1:80",
		"192.168.1.1:80",
		"10.0.0.1:80",
	}

	for _, target := range targets {
		conn, err := net.DialTimeout(
			"udp4",
			target,
			250*time.Millisecond,
		)
		if err != nil {
			continue
		}

		addr, ok := conn.LocalAddr().(*net.UDPAddr)
		conn.Close()

		if ok && usableIPv4(addr.IP) {
			return addr.IP.To4().String(), nil
		}
	}

	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	var fallback string

	for _, address := range addresses {
		network, ok := address.(*net.IPNet)
		if !ok || !usableIPv4(network.IP) {
			continue
		}

		ip := network.IP.To4()

		if ip.IsPrivate() {
			return ip.String(), nil
		}

		if fallback == "" {
			fallback = ip.String()
		}
	}

	if fallback != "" {
		return fallback, nil
	}

	return "", errors.New(
		"Could not detect a LAN IPv4 address.\n\n" +
			"Connect the PC and 3DS to the same network, " +
			"or configure CIA_QR_IP manually.",
	)
}

func findAvailablePort(ip string, start int) (net.Listener, error) {
	var lastErr error

	for offset := 0; offset < portSearchLimit; offset++ {
		port := start + offset

		if port > 65535 {
			break
		}

		address := net.JoinHostPort(
			ip,
			strconv.Itoa(port),
		)

		listener, err := net.Listen("tcp4", address)
		if err == nil {
			return listener, nil
		}

		lastErr = err

		if start == 0 {
			break
		}
	}

	return nil, fmt.Errorf(
		"could not start the HTTP server on %s: %w",
		ip,
		lastErr,
	)
}
