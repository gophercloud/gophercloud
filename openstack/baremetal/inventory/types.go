package inventory

import (
	"encoding/json"
	"fmt"
	"slices"
)

type BootInfoType struct {
	CurrentBootMode string `json:"current_boot_mode"`
	PXEInterface    string `json:"pxe_interface"`
}

type CPUType struct {
	Architecture string `json:"architecture"`
	Count        int    `json:"count"`
	// SocketCount is the number of physical CPU sockets.
	SocketCount   int         `json:"socket_count"`
	Flags         []string    `json:"flags"`
	Frequency     string      `json:"-"`
	ModelName     string      `json:"model_name"`
	RealFrequency json.Number `json:"frequency"`
}

type InterfaceType struct {
	BIOSDevName string `json:"biosdevname"`
	ClientID    string `json:"client_id"`
	HasCarrier  bool   `json:"has_carrier"`
	IPV4Address string `json:"ipv4_address"`
	IPV6Address string `json:"ipv6_address"`
	MACAddress  string `json:"mac_address"`
	Name        string `json:"name"`
	Product     string `json:"product"`
	SpeedMbps   int    `json:"speed_mbps"`
	Vendor      string `json:"vendor"`
	PCIAddress  string `json:"pci_address"`
}

type MemoryType struct {
	PhysicalMb int `json:"physical_mb"`
	Total      int `json:"total"`
}

type RootDiskType struct {
	Hctl               string `json:"hctl"`
	Model              string `json:"model"`
	Name               string `json:"name"`
	ByPath             string `json:"by_path"`
	Rotational         bool   `json:"rotational"`
	Serial             string `json:"serial"`
	Size               int64  `json:"size"`
	Vendor             string `json:"vendor"`
	Wwn                string `json:"wwn"`
	WwnVendorExtension string `json:"wwn_vendor_extension"`
	WwnWithExtension   string `json:"wwn_with_extension"`
}

type SystemFirmwareType struct {
	Version   string `json:"version"`
	BuildDate string `json:"build_date"`
	Vendor    string `json:"vendor"`
}

type SystemVendorType struct {
	Manufacturer string             `json:"manufacturer"`
	ProductName  string             `json:"product_name"`
	SerialNumber string             `json:"serial_number"`
	Firmware     SystemFirmwareType `json:"firmware"`
}

type InventoryType struct {
	BmcAddress   string           `json:"bmc_address"`
	Boot         BootInfoType     `json:"boot"`
	CPU          CPUType          `json:"cpu"`
	Disks        []RootDiskType   `json:"disks"`
	Interfaces   []InterfaceType  `json:"interfaces"`
	Memory       MemoryType       `json:"memory"`
	SystemVendor SystemVendorType `json:"system_vendor"`
	Hostname     string           `json:"hostname"`
}

func (inv *InventoryType) Compat() {
	inv.CPU.Frequency = string(inv.CPU.RealFrequency)
}

var emptyFrequency = []string{``, `""`, `null`}

func (t *CPUType) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}

	var cpuTypeCompat struct {
		Architecture string          `json:"architecture"`
		Count        int             `json:"count"`
		SocketCount  int             `json:"socket_count"`
		Flags        []string        `json:"flags"`
		Frequency    json.RawMessage `json:"frequency"`
		ModelName    string          `json:"model_name"`
	}
	if err := json.Unmarshal(data, &cpuTypeCompat); err != nil {
		return err
	}

	// This is the main point of this function: frequency can be an empty string
	if !slices.Contains(emptyFrequency, string(cpuTypeCompat.Frequency)) {
		if err := json.Unmarshal(cpuTypeCompat.Frequency, &t.RealFrequency); err != nil {
			return fmt.Errorf("unable to unmarshal frequency: %w", err)
		}
		t.Frequency = string(t.RealFrequency)
	}

	t.Architecture = cpuTypeCompat.Architecture
	t.Count = cpuTypeCompat.Count
	t.SocketCount = cpuTypeCompat.SocketCount
	t.Flags = cpuTypeCompat.Flags
	t.ModelName = cpuTypeCompat.ModelName
	return nil
}
