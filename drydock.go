package main

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

// TemplateDrydock is a minimal in-memory drydock: it demonstrates the
// contract (idempotent create, power state, IP assignment) without
// talking to any real hypervisor. Replace the TODO parts with calls
// to your platform's API.
type TemplateDrydock struct {
	mu             sync.Mutex
	baseURL        string
	apiToken       string
	timeoutSeconds int

	vms    map[string]*vmState
	nextIP int
}

type vmState struct {
	cpu     int
	ram     int
	ip      string
	running bool
}

func (d *TemplateDrydock) Init(config plugins.PluginConfig) error {
	d.baseURL = strings.TrimSpace(config.Conn["baseURL"])
	if d.baseURL == "" {
		return fmt.Errorf("baseURL is required")
	}
	d.apiToken = strings.TrimSpace(config.Conn["apiToken"])
	d.timeoutSeconds = 60
	if v := strings.TrimSpace(config.Settings["operationTimeoutSeconds"]); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			d.timeoutSeconds = n
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.vms == nil {
		d.vms = make(map[string]*vmState)
	}
	return nil
}

func vmKey(clusterName, name string) string { return clusterName + "/" + name }

func (d *TemplateDrydock) CreateVM(args plugins.CreateVMArgs) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.vms == nil {
		d.vms = make(map[string]*vmState)
	}
	key := vmKey(args.ClusterName, args.Name)
	if existing, ok := d.vms[key]; ok {
		if !args.Force {
			// Contract: resume — ensure powered on and return nil.
			existing.running = true
			return nil
		}
		delete(d.vms, key) // Force: destroy before recreating.
	}
	d.nextIP++
	ip := fmt.Sprintf("192.168.100.%d", 10+d.nextIP)
	d.vms[key] = &vmState{cpu: args.CPU, ram: args.RAM, ip: ip, running: true}
	slog.Info("creating VM", "cluster", args.ClusterName, "name", args.Name, "cpu", args.CPU, "ram", args.RAM, "ip", ip)
	// TODO: call your hypervisor/cloud API here — clone args.Template,
	// set CPU/RAM, attach args.Disks and args.Networks (per-object
	// params in Disk.DiskConfig / Network.NetworkConfig), regenerate
	// MAC/UUIDs, and power on. Respect d.timeoutSeconds via
	// context.WithTimeout on outbound calls.
	return nil
}

func (d *TemplateDrydock) DeleteVM(args plugins.DeleteVMArgs) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.vms, vmKey(args.ClusterName, args.Name)) // nil if absent, per contract
	slog.Info("deleting VM", "cluster", args.ClusterName, "name", args.Name)
	// TODO: power off and remove the VM and its disks via your API.
	return nil
}

func (d *TemplateDrydock) GetVMIP(args plugins.VMArgs) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	vm, ok := d.vms[vmKey(args.ClusterName, args.Name)]
	if !ok {
		return "", fmt.Errorf("vm %q not found", args.Name)
	}
	// TODO: poll your platform (guest agent, DHCP leases) until the
	// VM reports a non-loopback IPv4; the host may call this right
	// after CreateVM, before the guest has an address.
	return vm.ip, nil
}

func (d *TemplateDrydock) StartVM(args plugins.VMArgs) error {
	return d.setRunning(args, true)
}

func (d *TemplateDrydock) StopVM(args plugins.VMArgs) error {
	return d.setRunning(args, false)
}

func (d *TemplateDrydock) setRunning(args plugins.VMArgs, running bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	vm, ok := d.vms[vmKey(args.ClusterName, args.Name)]
	if !ok {
		return fmt.Errorf("vm %q not found", args.Name)
	}
	vm.running = running
	// TODO: power the VM on/off via your API.
	return nil
}

func (d *TemplateDrydock) GetVMPowerState(args plugins.VMArgs) (plugins.PowerState, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	vm, ok := d.vms[vmKey(args.ClusterName, args.Name)]
	if !ok {
		return plugins.PowerStateUnknown, nil
	}
	if vm.running {
		return plugins.PowerStateOn, nil
	}
	return plugins.PowerStateOff, nil
}
