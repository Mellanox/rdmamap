package rdmamap

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestGetRdmaDevices(t *testing.T) {
	rdmaDevices := GetRdmaDeviceList()
	t.Log("Devices: ", rdmaDevices)
}

func TestRdmaCharDevices(t *testing.T) {
	rdmaDevices := GetRdmaDeviceList()
	t.Log("Devices: ", rdmaDevices)

	for _, dev := range rdmaDevices {
		charDevices := GetRdmaCharDevices(dev)
		fmt.Printf("Rdma device: = %s", dev)
		t.Log(" Char devices: = ", charDevices)
	}
}

// createFakeSysfsDevice creates a subdirectory under classDir named entryName
// with an "ibdev" file containing rdmaDeviceName.
func createFakeSysfsDevice(t *testing.T, classDir, entryName, rdmaDeviceName string) {
	t.Helper()
	dir := filepath.Join(classDir, entryName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ibdev"), []byte(rdmaDeviceName+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestGetCharDevices_MultipleDevices(t *testing.T) {
	classDir := t.TempDir()
	createFakeSysfsDevice(t, classDir, "umad0", "mlx5_0")
	createFakeSysfsDevice(t, classDir, "umad1", "mlx5_0")

	devices := getCharDevices("mlx5_0", classDir, "umad")
	sort.Strings(devices)

	expected := []string{
		"/dev/infiniband/umad0",
		"/dev/infiniband/umad1",
	}
	if len(devices) != len(expected) {
		t.Fatalf("expected %d devices, got %d: %v", len(expected), len(devices), devices)
	}
	for i := range expected {
		if devices[i] != expected[i] {
			t.Errorf("device[%d] = %q, want %q", i, devices[i], expected[i])
		}
	}
}

func TestGetCharDevices_FiltersByPrefix(t *testing.T) {
	classDir := t.TempDir()
	createFakeSysfsDevice(t, classDir, "umad0", "mlx5_0")
	createFakeSysfsDevice(t, classDir, "issm0", "mlx5_0")

	devices := getCharDevices("mlx5_0", classDir, "umad")
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d: %v", len(devices), devices)
	}
	if devices[0] != "/dev/infiniband/umad0" {
		t.Errorf("got %q, want /dev/infiniband/umad0", devices[0])
	}
}

func TestGetCharDevices_FiltersByRdmaDevice(t *testing.T) {
	classDir := t.TempDir()
	createFakeSysfsDevice(t, classDir, "umad0", "mlx5_0")
	createFakeSysfsDevice(t, classDir, "umad1", "mlx5_1")

	devices := getCharDevices("mlx5_0", classDir, "umad")
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d: %v", len(devices), devices)
	}
	if devices[0] != "/dev/infiniband/umad0" {
		t.Errorf("got %q, want /dev/infiniband/umad0", devices[0])
	}
}

func TestGetCharDevices_NonexistentDir(t *testing.T) {
	devices := getCharDevices("mlx5_0", "/nonexistent/path", "umad")
	if devices != nil {
		t.Errorf("expected nil, got %v", devices)
	}
}

func TestGetCharDevices_EmptyDir(t *testing.T) {
	classDir := t.TempDir()
	devices := getCharDevices("mlx5_0", classDir, "umad")
	if len(devices) != 0 {
		t.Errorf("expected empty slice, got %v", devices)
	}
}

func TestGetCharDevices_ReturnsNilWhenNoMatch(t *testing.T) {
	classDir := t.TempDir()
	createFakeSysfsDevice(t, classDir, "issm0", "mlx5_0")

	devices := getCharDevices("mlx5_0", classDir, "umad")
	if len(devices) != 0 {
		t.Errorf("expected no devices, got %v", devices)
	}
}

func TestGetRdmaCharDevices_MultiPort(t *testing.T) {
	ucmDir := t.TempDir()
	umadDir := t.TempDir()
	uverbsDir := t.TempDir()

	origUcmDir := RdmaIbUcmDir
	origUmadDir := RdmaUmadDir
	origUverbsDir := RdmaUverbsDir
	origUcmDevice := RdmaUcmDevice
	defer func() {
		RdmaIbUcmDir = origUcmDir
		RdmaUmadDir = origUmadDir
		RdmaUverbsDir = origUverbsDir
		RdmaUcmDevice = origUcmDevice
	}()
	RdmaIbUcmDir = ucmDir
	RdmaUmadDir = umadDir
	RdmaUverbsDir = uverbsDir
	RdmaUcmDevice = "/nonexistent/rdma_cm"

	createFakeSysfsDevice(t, ucmDir, "ucm0", "mlx5_0")
	createFakeSysfsDevice(t, umadDir, "issm0", "mlx5_0")
	createFakeSysfsDevice(t, umadDir, "issm1", "mlx5_0")
	createFakeSysfsDevice(t, umadDir, "umad0", "mlx5_0")
	createFakeSysfsDevice(t, umadDir, "umad1", "mlx5_0")
	createFakeSysfsDevice(t, uverbsDir, "uverbs0", "mlx5_0")

	devices := GetRdmaCharDevices("mlx5_0")
	sort.Strings(devices)

	expected := []string{
		"/dev/infiniband/issm0",
		"/dev/infiniband/issm1",
		"/dev/infiniband/ucm0",
		"/dev/infiniband/umad0",
		"/dev/infiniband/umad1",
		"/dev/infiniband/uverbs0",
	}
	if len(devices) != len(expected) {
		t.Fatalf("expected %d devices, got %d: %v", len(expected), len(devices), devices)
	}
	for i := range expected {
		if devices[i] != expected[i] {
			t.Errorf("device[%d] = %q, want %q", i, devices[i], expected[i])
		}
	}
}

func TestGetRdmaUcmDevices_Found(t *testing.T) {
	tmpDir := t.TempDir()
	ucmFile := filepath.Join(tmpDir, "rdma_cm")
	if err := os.WriteFile(ucmFile, []byte(""), 0600); err != nil {
		t.Fatal(err)
	}

	origUcmDevice := RdmaUcmDevice
	defer func() { RdmaUcmDevice = origUcmDevice }()
	RdmaUcmDevice = ucmFile

	devices := getRdmaUcmDevices()
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d: %v", len(devices), devices)
	}
	if devices[0] != ucmFile {
		t.Errorf("got %q, want %q", devices[0], ucmFile)
	}
}

func TestGetRdmaUcmDevices_NotFound(t *testing.T) {
	origUcmDevice := RdmaUcmDevice
	defer func() { RdmaUcmDevice = origUcmDevice }()
	RdmaUcmDevice = "/nonexistent/rdma_cm"

	devices := getRdmaUcmDevices()
	if devices != nil {
		t.Errorf("expected nil, got %v", devices)
	}
}

func TestGetRdmaUcmDevices_WrongName(t *testing.T) {
	tmpDir := t.TempDir()
	wrongFile := filepath.Join(tmpDir, "not_rdma_cm")
	if err := os.WriteFile(wrongFile, []byte(""), 0600); err != nil {
		t.Fatal(err)
	}

	origUcmDevice := RdmaUcmDevice
	defer func() { RdmaUcmDevice = origUcmDevice }()
	RdmaUcmDevice = wrongFile

	devices := getRdmaUcmDevices()
	if devices != nil {
		t.Errorf("expected nil, got %v", devices)
	}
}

func TestGetRdmaCharDevices_WithRdmaCm(t *testing.T) {
	ucmDir := t.TempDir()
	umadDir := t.TempDir()
	uverbsDir := t.TempDir()
	rdmaCmDir := t.TempDir()
	rdmaCmFile := filepath.Join(rdmaCmDir, "rdma_cm")
	if err := os.WriteFile(rdmaCmFile, []byte(""), 0600); err != nil {
		t.Fatal(err)
	}

	origUcmDir := RdmaIbUcmDir
	origUmadDir := RdmaUmadDir
	origUverbsDir := RdmaUverbsDir
	origUcmDevice := RdmaUcmDevice
	defer func() {
		RdmaIbUcmDir = origUcmDir
		RdmaUmadDir = origUmadDir
		RdmaUverbsDir = origUverbsDir
		RdmaUcmDevice = origUcmDevice
	}()
	RdmaIbUcmDir = ucmDir
	RdmaUmadDir = umadDir
	RdmaUverbsDir = uverbsDir
	RdmaUcmDevice = rdmaCmFile

	createFakeSysfsDevice(t, umadDir, "umad0", "mlx5_0")
	createFakeSysfsDevice(t, uverbsDir, "uverbs0", "mlx5_0")

	devices := GetRdmaCharDevices("mlx5_0")
	sort.Strings(devices)

	expected := []string{
		rdmaCmFile,
		"/dev/infiniband/umad0",
		"/dev/infiniband/uverbs0",
	}
	sort.Strings(expected)

	if len(devices) != len(expected) {
		t.Fatalf("expected %d devices, got %d: %v", len(expected), len(devices), devices)
	}
	for i := range expected {
		if devices[i] != expected[i] {
			t.Errorf("device[%d] = %q, want %q", i, devices[i], expected[i])
		}
	}
}

func TestGetRdmaCharDevices_NoDevices(t *testing.T) {
	emptyDir := t.TempDir()

	origUcmDir := RdmaIbUcmDir
	origUmadDir := RdmaUmadDir
	origUverbsDir := RdmaUverbsDir
	origUcmDevice := RdmaUcmDevice
	defer func() {
		RdmaIbUcmDir = origUcmDir
		RdmaUmadDir = origUmadDir
		RdmaUverbsDir = origUverbsDir
		RdmaUcmDevice = origUcmDevice
	}()
	RdmaIbUcmDir = emptyDir
	RdmaUmadDir = emptyDir
	RdmaUverbsDir = emptyDir
	RdmaUcmDevice = "/nonexistent/rdma_cm"

	devices := GetRdmaCharDevices("mlx5_0")
	if len(devices) != 0 {
		t.Errorf("expected no devices, got %v", devices)
	}
}

func TestRdmaDeviceForNetdevice(_ *testing.T) {
	netdev := "ib0"
	rdmaDev, err := GetRdmaDeviceForNetdevice(netdev)
	if err == nil {
		fmt.Printf("netdev = %s, rdmadev = %s\n", netdev, rdmaDev)
	} else {
		fmt.Printf("rdma device not found for netdev = %s\n", netdev)
	}

	found := IsRDmaDeviceForNetdevice(netdev)
	fmt.Printf("rdma device %t for netdev = %s\n", found, netdev)

	netdev = "ens1f0"
	found = IsRDmaDeviceForNetdevice(netdev)
	fmt.Printf("rdma device %t for netdev = %s\n", found, netdev)

	netdev = loopBackIfName
	found = IsRDmaDeviceForNetdevice(netdev)
	fmt.Printf("rdma device %t for netdev = %s\n", found, netdev)
}

func TestRdmaDeviceStats(t *testing.T) {
	stats, err := GetRdmaSysfsAllPortsStats("mlx5_1")
	if err == nil {
		t.Log(stats)
	} else {
		t.Log("error is: ", err)
	}
}

func TestRdmaDeviceForPcidev(t *testing.T) {
	devs := GetRdmaDevicesForPcidev("0000:05:00.0")
	t.Log("rdma devs :", devs)
}

func TestRdmaDeviceForAuxdev(t *testing.T) {
	devs := GetRdmaDevicesForAuxdev("mlx5_core.sf.4")
	t.Log("rdma devs :", devs)
}

// createFakeSysfsCounter writes value to <classDir>/mlx5_0/ports/<port>/<dir>/<name>.
func createFakeSysfsCounter(t *testing.T, classDir, port, dir, name, value string) {
	t.Helper()
	d := filepath.Join(classDir, "mlx5_0", RdmaPortsdir, port, dir)
	if err := os.MkdirAll(d, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, name), []byte(value+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
}

// useFakeClassDir points RdmaClassDir at a new temporary directory for the test.
func useFakeClassDir(t *testing.T) string {
	t.Helper()
	orig := RdmaClassDir
	RdmaClassDir = t.TempDir()
	t.Cleanup(func() { RdmaClassDir = orig })
	return RdmaClassDir
}

func TestGetRdmaSysfsAllStats_PortWithOnlyCounters(t *testing.T) {
	classDir := useFakeClassDir(t)
	createFakeSysfsCounter(t, classDir, "1", RdmaCountersDir, "port_rcv_data", "100")

	got, err := GetRdmaSysfsAllStats("mlx5_0", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Port != 1 {
		t.Errorf("Port = %d, want 1", got.Port)
	}
	if want := []RdmaStatEntry{{"port_rcv_data", 100}}; !reflect.DeepEqual(got.Stats, want) {
		t.Errorf("Stats = %v, want %v", got.Stats, want)
	}
	if len(got.HwStats) != 0 {
		t.Errorf("HwStats = %v, want none", got.HwStats)
	}
}

func TestGetRdmaSysfsAllStats_PortWithOnlyHwCounters(t *testing.T) {
	classDir := useFakeClassDir(t)
	createFakeSysfsCounter(t, classDir, "2", RdmaHwCountersDir, "out_of_buffer", "7")

	got, err := GetRdmaSysfsAllStats("mlx5_0", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Port != 2 {
		t.Errorf("Port = %d, want 2", got.Port)
	}
	if want := []RdmaStatEntry{{"out_of_buffer", 7}}; !reflect.DeepEqual(got.HwStats, want) {
		t.Errorf("HwStats = %v, want %v", got.HwStats, want)
	}
	if len(got.Stats) != 0 {
		t.Errorf("Stats = %v, want none", got.Stats)
	}
}

func TestGetRdmaSysfsAllStats_ReturnsReadError(t *testing.T) {
	classDir := useFakeClassDir(t)
	createFakeSysfsCounter(t, classDir, "1", RdmaCountersDir, "port_rcv_data", "100")
	// hw_counters exists but cannot be listed as a directory.
	hw := filepath.Join(classDir, "mlx5_0", RdmaPortsdir, "1", RdmaHwCountersDir)
	if err := os.WriteFile(hw, nil, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := GetRdmaSysfsAllStats("mlx5_0", 1); err == nil {
		t.Fatal("expected an error for an unreadable hw_counters directory, got nil")
	}
}

func TestGetRdmaSysfsAllPortsStats_MixedPorts(t *testing.T) {
	classDir := useFakeClassDir(t)
	createFakeSysfsCounter(t, classDir, "1", RdmaCountersDir, "port_rcv_data", "100")
	createFakeSysfsCounter(t, classDir, "1", RdmaHwCountersDir, "out_of_buffer", "7")
	createFakeSysfsCounter(t, classDir, "2", RdmaCountersDir, "port_rcv_data", "200")

	got, err := GetRdmaSysfsAllPortsStats("mlx5_0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sort.Slice(got.PortStats, func(i, j int) bool { return got.PortStats[i].Port < got.PortStats[j].Port })
	want := []RdmaPortStats{
		{Port: 1, Stats: []RdmaStatEntry{{"port_rcv_data", 100}}, HwStats: []RdmaStatEntry{{"out_of_buffer", 7}}},
		{Port: 2, Stats: []RdmaStatEntry{{"port_rcv_data", 200}}},
	}
	if !reflect.DeepEqual(got.PortStats, want) {
		t.Errorf("PortStats = %+v, want %+v", got.PortStats, want)
	}
}
