package ports

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

var tcpStates = map[string]string{
	"01": "ESTABLISHED",
	"02": "SYN_SENT",
	"03": "SYN_RECV",
	"04": "FIN_WAIT1",
	"05": "FIN_WAIT2",
	"06": "TIME_WAIT",
	"07": "CLOSE",
	"08": "CLOSE_WAIT",
	"09": "LAST_ACK",
	"0A": "LISTEN",
	"0B": "CLOSING",
	"0C": "NEW_SYN_RECV",
}

func giveNetworkAdress(host, port string) (string, error) {
	decoded, err := hex.DecodeString(host)
	decodedPort, err := hex.DecodeString(port)

	//reverse the address
	for i, j := 0, len(decoded)-1; i < j; i, j = i+1, j-1 {
		decoded[i], decoded[j] = decoded[j], decoded[i]
	}

	portMergeResult := binary.BigEndian.Uint16(decodedPort) // merge two bytes into one number for port
	ip := net.IP(decoded).String()
	address := net.JoinHostPort(ip, strconv.Itoa(int(portMergeResult)))
	if err != nil {
		return "", err
	}

	return address, nil

}

func readeFileANdOutPuT(filePAth string) {
	data, err := os.ReadFile(filePAth)
	if err != nil {
		fmt.Printf("%d", err)
	}
	rawData := strings.Split(string(data), "\n")

	fmt.Printf("%-48s | %-48s | %s\n", "LOCAL ADDRESS", "REMOTE ADDRESS", "STATE")
	fmt.Printf("%s-+-%s-+-%s\n", strings.Repeat("-", 48), strings.Repeat("-", 48), strings.Repeat("-", 12))

	for _, data := range rawData[1:] {

		dataArray := strings.Split(strings.TrimSpace(data), " ")
		if len(dataArray) < 2 {
			continue
		}
		_localRawNetWorkAddress := strings.Split(dataArray[1], ":")
		_RemoteRawNetWorkAddress := strings.Split(dataArray[2], ":")
		connectionStatus := tcpStates[dataArray[3]]

		localAdress, err := giveNetworkAdress(_localRawNetWorkAddress[0], _localRawNetWorkAddress[1])
		remoteAddress, err := giveNetworkAdress(_RemoteRawNetWorkAddress[0], _RemoteRawNetWorkAddress[1])

		if err != nil {
			return
		}

		fmt.Printf("%-48s | %-48s | %s\n", localAdress, remoteAddress, connectionStatus)

	}
}

func ListPorts() {

	const TCP_IPV4_PORTS_FILE_PATH = "/proc/net/tcp"
	const TCP_IPV6_PORTS_FILE_PATH = "/proc/net/tcp6"
	const UDP_IPV4_PORTS_FILE_PATH = "/proc/net/udp"
	const UDP_IPV6_PORTS_FILE_PATH = "/proc/net/udp6"
	fmt.Printf("\n\n%66s\n\n", "┌── TCP / IPv4 ──┐")
	readeFileANdOutPuT(TCP_IPV4_PORTS_FILE_PATH)
	fmt.Printf("\n\n%66s\n\n", "┌── TCP / IPv6 ──┐")
	readeFileANdOutPuT(TCP_IPV6_PORTS_FILE_PATH)
	fmt.Printf("\n\n%66s\n\n", "┌── UDP / IPv4 ──┐")
	readeFileANdOutPuT(UDP_IPV4_PORTS_FILE_PATH)
	fmt.Printf("\n\n%66s\n\n", "┌── UDP / IPv6 ──┐")
	readeFileANdOutPuT(UDP_IPV6_PORTS_FILE_PATH)

}
