# HarborMaster drydock template

<a href="#contributors"><img src="https://img.shields.io/badge/all_contributors-0-orange.svg?style=flat-square" alt="All Contributors"></a>

A minimal [HarborMaster](https://github.com/goharbormaster/harbormaster)
**drydock** plugin you can copy to write your own: it demonstrates the
plugin contract (connection/additional/settings/per-node schemas,
idempotent VM lifecycle, power actions) with an in-memory fake backend.
Replace the `TODO` parts in `drydock.go` with calls to your
hypervisor/cloud API.

Drydock plugins are standalone RPC binaries implementing
`plugins.PluginProvider` from the public SDK (`pkg/plugins` in the main
repository). HarborMaster ships with a fleet of ready-made drydocks
(VMware Workstation, Proxmox VE, Hetzner, vSphere, Incus, Docker,
libvirt, OpenStack, EC2, …) — and anyone can write one the same way.
Full guide: [docs/drydocks.md](https://github.com/goharbormaster/harbormaster/blob/main/docs/drydocks.md).

## Quickstart

1. **Rename the module** in `go.mod` (e.g.
   `github.com/<your-org>/harbormaster-<your-platform>`) and pick your
   platform name — the binary file stem becomes the plugin name in
   HarborMaster (`<your-platform>.hdp`).
2. **Point the SDK replace** at a HarborMaster checkout next to this
   folder (`../harbormaster`), or at a tagged version once published.
3. **Implement the TODOs** in `drydock.go`: `Init` validation, then
   `CreateVM` (clone template, attach disks/networks, unique
   MAC/UUIDs, power on — idempotent when the VM exists and `Force` is
   false), `DeleteVM`, `GetVMIP` (poll until a non-loopback IPv4),
   `StartVM`/`StopVM`, `GetVMPowerState`. Declare your fields in
   `schema.go` (give every field a `Hint`).
4. **Test**: `go test ./...`
5. **Build** (the file stem is the plugin name):

   ```bash
   # per platform
   CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -o myplatform.hdp .
   CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o myplatform.hdp .
   CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o myplatform.hdp .
   ```

6. **Install** into HarborMaster: upload the binary in
   **Drydocks → Install Drydock**, attach your `README.md` (shown as
   the plugin description), or use the CLI:
   `harbormaster drydock install --from-source <you>/<repo>` (builds
   from source on your machine, verifies SHA-256 for release downloads).

## Contract notes

- `Init` receives three namespaces: `Conn` (credentials), `Additional`
  (per-deployment), `Settings` (operator settings from
  Settings → Drydocks). Fall back to schema `Default`s in `Init` —
  the host does not fill them in.
- Log structured JSON to stderr in hclog shape (`@message`/`@level`);
  lines with a `"cluster"` attribute are mirrored into the cluster's
  job log in the UI.
- There is no context on the RPC methods: cancelling a job kills the
  plugin process. Bound outbound calls with `context.WithTimeout`.
- Per-node schema fields (Target `disk`/`network`) arrive per object
  in `Disk.DiskConfig` / `Network.NetworkConfig`.

See [docs/drydocks.md](https://github.com/goharbormaster/harbormaster/blob/main/docs/drydocks.md)
and the reference drydocks in the
[goharbormaster](https://github.com/goharbormaster) organization for
worked examples (HTTP API, subprocess CLI, and cloud styles).

Licensed under Apache-2.0.


## Contributors

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->

This project follows the [all-contributors](https://github.com/all-contributors/all-contributors) specification. Contributions of any kind welcome!
