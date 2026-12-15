package main

import plugins "github.com/goharbormaster/harbormaster/pkg/plugins"

// Connection fields: credentials for your hypervisor/cloud API.
// Rendered in the deploy dialog; values arrive in PluginConfig.Conn.
var ConnectionSchema = []plugins.ConnFieldSchema{
	{
		Key:         "baseURL",
		Label:       "Hypervisor API URL",
		Type:        "text",
		Placeholder: "https://hypervisor.example.com",
		Hint:        "Base URL of your hypervisor or cloud API, without a trailing path (for example https://pve.example.com:8006).",
		Required:    true,
	},
	{
		Key:      "apiToken",
		Label:    "API token",
		Type:     "password",
		Hint:     "API token or access key for the URL above. Stored on the cluster record and redacted in API responses.",
		Required: true,
	},
}

// Additional fields: per-deployment knobs (not credentials).
// Values arrive in PluginConfig.Additional.
var AdditionalSchema = []plugins.AdditionalFieldSchema{
	{
		ConnFieldSchema: plugins.ConnFieldSchema{
			Key:     "image",
			Label:   "Node image / template",
			Type:    "text",
			Default: "ubuntu-24.04",
			Hint:    "Template or image name new VMs are cloned from (for example ubuntu-24.04 or a template VM name).",
		},
	},
	{
		ConnFieldSchema: plugins.ConnFieldSchema{
			Key:         "networks",
			Label:       "Networks",
			Type:        "stringlist",
			Placeholder: "prod-network",
			Hint:        "One network name per row. Nodes are assigned round-robin by node number (worker-01 takes the first, worker-02 the second, wrapping).",
		},
	},
}

// Settings fields: operator-editable server-wide values, rendered in
// Settings → Drydocks and delivered at Init as PluginConfig.Settings.
// The host does not fill in defaults — fall back to Default in Init.
var SettingsSchema = []plugins.SettingsFieldSchema{
	{
		Key:         "operationTimeoutSeconds",
		Label:       "Operation timeout (seconds)",
		Type:        "number",
		Default:     "60",
		Description: "Per-request timeout for hypervisor API calls.",
		Hint:        "Whole seconds. Used as the HTTP client timeout for API calls made during VM operations.",
	},
	{
		Key:         "pollIntervalSeconds",
		Label:       "Poll interval (seconds)",
		Type:        "number",
		Default:     "5",
		Description: "Interval between VM state polls while waiting for an IP or power transition.",
		Hint:        "Whole seconds between status polls (for example while waiting for DHCP).",
	},
}

// Per-node fields: rendered per disk / per network interface in the
// deploy form and the Add Node dialog. Values arrive in
// Disk.DiskConfig / Network.NetworkConfig by key.
var PerNodeSchema = []plugins.PerNodeFieldSchema{
	{
		ConnFieldSchema: plugins.ConnFieldSchema{
			Key:     "diskController",
			Label:   "Disk controller",
			Type:    "select",
			Default: "virtio",
			Hint:    "Controller type for this disk (virtio for paravirtualized guests, scsi otherwise).",
		},
		Options: []string{"virtio", "scsi"},
		Target:  plugins.PerNodeTargetDisk,
	},
	{
		ConnFieldSchema: plugins.ConnFieldSchema{
			Key:     "networkType",
			Label:   "Network type",
			Type:    "select",
			Default: "bridge",
			Hint:    "How this interface attaches to the host network (bridge = shared segment, nat = routed via the host).",
		},
		Options: []string{"bridge", "nat"},
		Target:  plugins.PerNodeTargetNetwork,
	},
}
