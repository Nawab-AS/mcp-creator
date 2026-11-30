package network

import (
	"fmt"
	"math/rand/v2"
	"net"
)

func IsPortAvailable(port int) (bool, error) {
	if port < MinPort || port > MaxPort {
		return false, fmt.Errorf("port must be between %d and %d (inclusive)", MinPort, MaxPort)
	}

	// port used by other processes
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return false, fmt.Errorf("port `%d` is already in use", port)
	}
	_ = ln.Close()
	return true, nil
}

func GetAvailablePort() int {
	for i := 0; i < 100; i++ {
		port := rand.IntN(MaxPort-MinPort+1) + MinPort
		if _, err := IsPortAvailable(port); err == nil {
			return port
		}
	}
	return -1 // If you actually get this, Good luck! You'll need it
}

// mapping to network struct
func (n *Network) IsPortAvailable(port int) (bool, error) {
	return IsPortAvailable(port)
}

func (n *Network) GetAvailablePort() int {
	return GetAvailablePort()
}
