package main

import (
	"testing"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

func TestSchemas(t *testing.T) {
	d := &TemplateDrydock{}
	if s, _ := d.GetConnectionSchema(); len(s) == 0 {
		t.Error("connection schema is empty")
	}
	if s, _ := d.GetAdditionalSchema(); len(s) == 0 {
		t.Error("additional schema is empty")
	}
	if s, _ := d.GetSettingsSchema(); len(s) == 0 {
		t.Error("settings schema is empty")
	}
	if s, _ := d.GetPerNodeSchema(); len(s) == 0 {
		t.Error("per-node schema is empty")
	}
	for _, f := range ConnectionSchema {
		if f.Hint == "" {
			t.Errorf("connection field %q has no Hint", f.Key)
		}
	}
	for _, f := range PerNodeSchema {
		if f.Target != plugins.PerNodeTargetDisk && f.Target != plugins.PerNodeTargetNetwork {
			t.Errorf("per-node field %q has invalid Target %q", f.Key, f.Target)
		}
	}
}

func TestInitRequiresBaseURL(t *testing.T) {
	d := &TemplateDrydock{}
	if err := d.Init(plugins.PluginConfig{}); err == nil {
		t.Fatal("Init without baseURL must fail")
	}
}

func TestVMLifecycle(t *testing.T) {
	d := &TemplateDrydock{}
	if err := d.Init(plugins.PluginConfig{Conn: map[string]string{"baseURL": "https://hypervisor.example.com"}}); err != nil {
		t.Fatal(err)
	}
	args := plugins.CreateVMArgs{
		VMArgs: plugins.VMArgs{ClusterName: "demo", Name: "demo-w-01"},
		CPU:    2,
		RAM:    2048,
	}
	if err := d.CreateVM(args); err != nil {
		t.Fatal(err)
	}
	// Idempotent resume: creating again without Force is a no-op.
	if err := d.CreateVM(args); err != nil {
		t.Fatal(err)
	}
	ip, err := d.GetVMIP(args.VMArgs)
	if err != nil || ip == "" {
		t.Fatalf("GetVMIP = %q, %v", ip, err)
	}
	if err := d.StopVM(args.VMArgs); err != nil {
		t.Fatal(err)
	}
	if ps, _ := d.GetVMPowerState(args.VMArgs); ps != plugins.PowerStateOff {
		t.Fatalf("power state after stop = %v, want off", ps)
	}
	if err := d.StartVM(args.VMArgs); err != nil {
		t.Fatal(err)
	}
	if ps, _ := d.GetVMPowerState(args.VMArgs); ps != plugins.PowerStateOn {
		t.Fatalf("power state after start = %v, want on", ps)
	}
	if err := d.DeleteVM(plugins.DeleteVMArgs{VMArgs: args.VMArgs}); err != nil {
		t.Fatal(err)
	}
	if ps, _ := d.GetVMPowerState(args.VMArgs); ps != plugins.PowerStateUnknown {
		t.Fatalf("power state after delete = %v, want unknown", ps)
	}
}
