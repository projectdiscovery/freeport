package freeport

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetFreePort(t *testing.T) {
	t.Run("UDP Port", func(t *testing.T) {
		port, err := GetFreePort("127.0.0.1", UDP)
		require.Nil(t, err)
		require.NotNil(t, port)
		require.Equal(t, "127.0.0.1", port.Address)
	})
	t.Run("TCP Port", func(t *testing.T) {
		port, err := GetFreePort("127.0.0.1", TCP)
		require.Nil(t, err)
		require.NotNil(t, port)
		require.Equal(t, "127.0.0.1", port.Address)
	})
	t.Run("TCP Port on unknown address", func(t *testing.T) {
		port, err := GetFreePort("1.2.3.4", TCP)
		require.NotNil(t, err)
		require.Nil(t, port)
	})
}

func TestGetFreePorts(t *testing.T) {
	wanted := 10
	t.Run("UDP Ports", func(t *testing.T) {
		ports, err := GetFreePorts("127.0.0.1", UDP, wanted)
		require.Nil(t, err)
		require.Len(t, ports, wanted)
	})
	t.Run("TCP Ports", func(t *testing.T) {
		ports, err := GetFreePorts("127.0.0.1", TCP, wanted)
		require.Nil(t, err)
		require.Len(t, ports, wanted)
	})
	t.Run("Error on too many ports", func(t *testing.T) {
		ports, err := GetFreePorts("1.2.3.4", TCP, 70000)
		require.NotNil(t, err)
		require.Nil(t, ports)
	})
}

func TestGetFreePortInRange(t *testing.T) {
	t.Run("UDP in range", func(t *testing.T) {
		min, max := 10000, 20000
		port, err := GetFreePortInRange("127.0.0.1", UDP, min, max)
		require.Nil(t, err)
		require.NotNil(t, port)
		require.True(t, min <= port.Port && port.Port <= max)
		require.Equal(t, "127.0.0.1", port.Address)
	})
	t.Run("TCP in range", func(t *testing.T) {
		min, max := 10000, 20000
		port, err := GetFreePortInRange("127.0.0.1", TCP, min, max)
		require.Nil(t, err)
		require.NotNil(t, port)
		require.True(t, min <= port.Port && port.Port <= max)
		require.Equal(t, "127.0.0.1", port.Address)
	})
	t.Run("Invalid Interval", func(t *testing.T) {
		min, max := 20000, 10000
		port, err := GetFreePortInRange("127.0.0.1", TCP, min, max)
		require.NotNil(t, err)
		require.Nil(t, port)
	})
}

func TestGetFreePortIPv6(t *testing.T) {
	if _, err := net.Listen("tcp", "[::1]:0"); err != nil {
		t.Skip("no IPv6 loopback")
	}
	for _, address := range []string{"::1", "[::1]"} {
		for _, protocol := range []Protocol{TCP, UDP} {
			port, err := GetFreePort(address, protocol)
			require.Nil(t, err, "%s %s", address, protocol)
			require.NotNil(t, port)
			require.Equal(t, address, port.Address)
			require.NotZero(t, port.Port)

			port, err = GetPort(protocol, address, port.Port)
			require.Nil(t, err, "%s %s", address, protocol)
			require.NotNil(t, port)
		}
	}
}

func TestGetFreePortOnInterface(t *testing.T) {
	loopback := ""
	interfaces, err := net.Interfaces()
	require.Nil(t, err)
	for _, itf := range interfaces {
		if itf.Flags&net.FlagLoopback != 0 && itf.Flags&net.FlagUp != 0 {
			loopback = itf.Name
			break
		}
	}
	if loopback == "" {
		t.Skip("no loopback interface")
	}
	for _, protocol := range []Protocol{TCP, UDP} {
		port, err := GetFreePortOnInterface(loopback, protocol)
		require.Nil(t, err)
		require.NotNil(t, port)
		require.NotNil(t, net.ParseIP(port.Address), "address %q should be a plain IP", port.Address)
		require.NotZero(t, port.Port)
	}
}

// A host in brackets, as in a host:port value, is accepted as it was before
// IPv6 hosts were joined with net.JoinHostPort.
func TestJoinHostPortBracketedHost(t *testing.T) {
	for address, want := range map[string]string{
		"127.0.0.1":     "127.0.0.1:0",
		"[127.0.0.1]":   "127.0.0.1:0",
		"::1":           "[::1]:0",
		"[::1]":         "[::1]:0",
		"fe80::1%lo0":   "[fe80::1%lo0]:0",
		"[fe80::1%lo0]": "[fe80::1%lo0]:0",
		"localhost":     "localhost:0",
	} {
		hostport := joinHostPort(address, "0")
		require.Equal(t, want, hostport, address)
		_, err := net.ResolveTCPAddr("tcp", hostport)
		require.Nil(t, err, address)
	}
}
