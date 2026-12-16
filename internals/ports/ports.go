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
func ListPorts() {

	const TCP_IPV4_PORTS_FILE_PATH = "/proc/net/tcp"
	data, err := os.ReadFile(TCP_IPV4_PORTS_FILE_PATH)
	if err != nil {
		fmt.Printf("%d", err)
	}
	rawData := strings.Split(string(data), "\n")

	for _, data := range rawData[1:] {

		dataArray := strings.Split(strings.TrimSpace(data), " ")
		if len(dataArray) < 2 {
			continue
		}
		_localRawNetWorkAddress := strings.Split(dataArray[1], ":")
		_RemoteRawNetWorkAddress := strings.Split(dataArray[2], ":")

		localAdress, err := giveNetworkAdress(_localRawNetWorkAddress[0], _localRawNetWorkAddress[1])
		remoteAddress, err := giveNetworkAdress(_RemoteRawNetWorkAddress[0], _RemoteRawNetWorkAddress[1])

		if err != nil {
			return
		}

		fmt.Println(localAdress, "     ", remoteAddress)

	}

}
