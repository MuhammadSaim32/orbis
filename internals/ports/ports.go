package ports

import (
	"fmt"
	"os"
)

func ListPorts() {

	var tcpPorts = "/proc/net/tcp"
	data, err := os.ReadFile(tcpPorts)
	if err != nil {
		fmt.Printf("%d", err)
	}
	fmt.Printf("%v", data)

}
