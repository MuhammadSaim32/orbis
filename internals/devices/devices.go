package devices

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func ListDisk() {

	type DeviceInfo struct {
		Name   string
		Vendor string
		Model  string
		Size   int
	}

	const path = "/sys/block"

	data, err := os.ReadDir(path)

	if err != nil {
		fmt.Println("Error reading block devices:", err)
		return
	}

	var diskInfoSlice []DeviceInfo
	partitionPahs := make(map[string][]string)

	for _, item := range data {
		fullPath := filepath.Join(path, item.Name())
		vender, err := os.ReadFile(fullPath + "/device/vendor")
		if err != nil {
			fmt.Println("Error reading block devices:", err)
			return
		}
		model, err := os.ReadFile(fullPath + "/device/model")

		if err != nil {
			fmt.Println("Error reading block devices:", err)
			return
		}

		size, err := os.ReadFile(fullPath + "/size")

		if err != nil {
			fmt.Println("Error reading block devices:", err)
			return
		}

		sectors, err := strconv.Atoi(strings.TrimSpace(string(size)))

		if err != nil {
			return
		}

		partitionPahs[item.Name()] = []string{}

		diskInfoSlice = append(diskInfoSlice, DeviceInfo{
			Name:   item.Name(),
			Vendor: strings.TrimSpace(string(vender)),
			Model:  strings.TrimSpace(string(model)),
			Size:   (sectors * 512) / (1024 * 1024 * 1024),
		})
	}

	//we are using "/proc/mounts paht here so that we can get all the mount point and then find all the partion for the disk"

	rawContent, err := os.ReadFile("/proc/mounts")

	mountdata := string(rawContent)
	lines := strings.Split(mountdata, "\n")
	for _, value := range lines {
		newdata := strings.Split(value, " ")[0]
		mountpath := strings.Split(value, " ")
		if len(mountpath) < 2 {
			continue
		}

		for key := range partitionPahs {
			if strings.Contains(newdata, key) {
				partitionPahs[key] = append(partitionPahs[key], mountpath[1])
			}
		}

	}

	if err != nil {
		return
	}

	type deviceSize struct {
		remainginperncentage uint64
		reaminginbytes       uint64
	}
	showmap := make(map[string]deviceSize)
	var stat unix.Statfs_t
	for key := range partitionPahs {
		remainingPercent := uint64(0)
		total := uint64(0)
		availableBytes := uint64(0)
		for _, value := range partitionPahs[key] {

			err := unix.Statfs(value, &stat)
			if err != nil {
				return
			}
			availableBytes += uint64(stat.Bavail) * uint64(stat.Bsize)
			total += uint64(stat.Blocks) * uint64(stat.Bsize)

		}

		if total == 0 {
			showmap[key] = deviceSize{}
			continue
		}
		remainingPercent = ((availableBytes * 100) / total)

		showmap[key] = deviceSize{
			remainginperncentage: remainingPercent,
			reaminginbytes:       availableBytes,
		}
	}

	for _, item := range diskInfoSlice {
		fmt.Println("┌────────────────────────────")
		fmt.Printf("│ Name:             %s\n", item.Name)
		fmt.Printf("│ Vendor:           %s\n", item.Vendor)
		fmt.Printf("│ Model:            %s\n", item.Model)
		fmt.Printf("│ Size:             %d GB\n", item.Size)
		fmt.Printf("│ Remaining:        %d%%\n", showmap[item.Name].remainginperncentage)
		fmt.Printf("│ Remaining bytes:  %d\n", showmap[item.Name].reaminginbytes/(1024*1024))
		fmt.Println("└────────────────────────────")
		fmt.Println()
	}

}
