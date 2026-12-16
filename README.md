# jetson_exporter

Prometheus exporter for NVIDIA Jetson hardware metrics: GPU load and clock, temperatures, power rails, fan, hardware
engine clocks, board identity and power mode.

- **Reads only when Prometheus collects.** No background polling, and no helper daemon such as jtop's service.
- **Doesn't need root.** It reads sysfs. The GPU load on Thor comes from NVML, which needs access to the NVIDIA
  device nodes.
- **Never keeps NVML open,** and leaves a powered-down GPU alone. An open NVML keeps a Thor GPU powered: about 9 W at
  idle.
- **Publishes no sample for a value it can't read.** It never fills in a 0.
- **Finds sensors by what the kernel reports**, not by a list of boards, so vendor carrier boards work too.

Generic host metrics (CPU, memory, disk, network) are left to
[node_exporter](https://github.com/prometheus/node_exporter); run both.

## Tested boards

| Board | L4T | Fixture |
|---|---|---|
| AGX Orin Developer Kit (p3701-0005) | 36.4.3 | `testdata/fixtures/agx-orin-r36.4.3.txtar` |
| AGX Thor Developer Kit (p3834-0008) | 38.2.1 | `testdata/fixtures/agx-thor-devkit-r38.2.1.txtar` |
| Orin Nano Developer Kit Super (p3767-0005) | 39.2.2 | `testdata/fixtures/orin-nano-r39.2.2.txtar` |

## Install

### Debian package (arm64)

```sh
sudo apt install ./jetson-exporter_<version>_arm64.deb
```

The package (`jetson-exporter`; Debian names may not contain `_`):
- installs `/usr/bin/jetson_exporter` and the systemd service `jetson_exporter`;
- creates the system user `jetson_exporter` and adds it to the `video` and `render` groups;
- starts the service on port **10065**.

Options go in a drop-in: `sudo systemctl edit jetson_exporter`, then add
`ExecStart=` followed by `ExecStart=/usr/bin/jetson_exporter <flags>`.

### Container

```sh
docker run -d --name jetson_exporter --restart unless-stopped \
  --net host -v /:/host:ro --runtime nvidia \
  ghcr.io/raidyn-ai/jetson_exporter
```

- `-v /:/host:ro` gives the exporter the host's sysfs, `/etc/nv_tegra_release` and the nvpmodel status. The image runs
  with `--path.root=/host`.
- `--runtime nvidia` is only needed for the GPU load on Thor. The image sets `NVIDIA_VISIBLE_DEVICES=all` and
  `NVIDIA_DRIVER_CAPABILITIES=utility`, so the runtime mounts `libnvidia-ml` into the container; nothing else is needed.

### Flags

| Flag | Default | |
|---|---|---|
| `--web.listen-address` | `:10065` | Address to serve on. |
| `--web.telemetry-path` | `/metrics` | Path for metrics. |
| `--path.root` | `/` | Root of the Jetson's filesystem, e.g. `/host` in a container. |
| `--log.level` | `info` | `debug`, `info`, `warn` or `error`. |
| `--version` | | Print the version and exit. |

## Metrics

| Metric | Labels | Meaning |
|---|---|---|
| `jetson_info` | `model`, `module`, `soc`, `l4t` | Board identity, always 1. `module` is the part number, e.g. `p3767-0005`. |
| `jetson_temperature_celsius` | `zone` | Thermal zones (`cpu`, `gpu`, `tj`, `soc0`, ...). A zone that can't be read right now has no sample. |
| `jetson_power_watts`, `jetson_power_volts`, `jetson_power_amperes` | `rail`, `sensor` | Power monitor rails (`ina3221`, `ina238`). |
| `jetson_power_input_watts` | `rail` | The rail that measures the board's total input (`VIN`, `VDD_IN` or `POM_5V_IN`), where there is one. AGX Orin has none. |
| `jetson_gpu_powered` | | 1 when the GPU is powered, 0 when it's powered down (its thermal zone can't be read). |
| `jetson_gpu_load_ratio` | | GPU load, 0–1. 0 while the GPU is powered down. |
| `jetson_gpu_frequency_hertz` | `state` | `current`, `min`, `max`. No `current` while the GPU is powered down. |
| `jetson_engine_frequency_hertz` | `engine`, `device` | Clocks of the video, image and vision engines (`vic`, `nvdec`, `nvjpg`, ...). |
| `jetson_fan_speed_ratio` | `fan` | Fan PWM duty cycle, 0–1. |
| `jetson_fan_rpm` | `fan` | Fan speed from the tachometer. |
| `jetson_power_mode_info` | `mode` | The active nvpmodel mode (e.g. `MAXN`, `25W`), always 1. |
| `jetson_collector_success`, `jetson_collector_duration_seconds` | `collector` | Per part of the exporter. |
| `jetson_exporter_build_info` | `version`, `revision`, ... | Build information. |

**Don't sum `jetson_power_watts`.** Rails overlap: the input rail contains the others, and the rails don't cover the
whole board. Use `jetson_power_input_watts` for the total where the board has an input rail.

## GPU load on Thor

Orin publishes the GPU load in sysfs. Thor doesn't, so the exporter asks NVML. It does this only when the GPU is
powered, and it opens and closes NVML within each collection.

NVML needs read access to the NVIDIA device nodes (`/dev/nvidia*`). The Debian package adds the service user to
`video` and `render` for that. If your image has no such groups, grant the user access to those device nodes yourself.
Everything except the Thor GPU load works without it.

## Contributing a board

Record what the exporter reads on your board, without root and without writing anything on the device:

```sh
ssh user@jetson sh -s < scripts/capture-fixture.sh > testdata/fixtures/<board>-r<l4t>.txtar
```

Name the fixture after the board and L4T version, never after the device. Check it contains nothing private: the
tests reject IPv4 addresses and `serial-number` files, and any regular expression in the `FIXTURE_DENY` environment
variable, for example your own hostnames (`FIXTURE_DENY='host-a|site-b' go test ./internal/fixture/`). CI reads
`FIXTURE_DENY` from the repository secret of the same name. Then run
`go test ./cmd/... -update` and review the new `testdata/golden/<fixture>.prom`.

## Building

```sh
go test -race ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build ./cmd/jetson_exporter
go run github.com/goreleaser/goreleaser/v2@latest release --snapshot --clean
```

NVML is loaded at runtime with [purego](https://github.com/ebitengine/purego), so there is no cgo. The binary is still
dynamically linked against glibc, for `dlopen`.

## License

Apache License 2.0, see [LICENSE](LICENSE).
