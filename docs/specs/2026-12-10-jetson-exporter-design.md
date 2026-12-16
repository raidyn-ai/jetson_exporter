# jetson_exporter: design

Date: 2026-12-10. Status: accepted; implemented in the first version.

## Why

We want hardware metrics from our Jetson devices in Prometheus: GPU load,
temperatures, power, fan and engine clocks. This covers AGX Thor, AGX Orin and
Orin Nano. node_exporter covers the generic host metrics; this exporter is the
Jetson half.

The exporter only publishes raw metrics. Combining, renaming and comparing them
across boards is done in Prometheus ("we can work the magic in Prometheus").

It will be a public repository with release artifacts that anyone with a
Jetson can use.

## Goals

- One exporter for Orin Nano, AGX Orin and AGX Thor, on JetPack 6 (L4T 36) and
  JetPack 7 (L4T 38 and 39).
- Works on vendor images, not only on NVIDIA's developer-kit images. It finds
  sensors by what the kernel reports, not by a fixed list of boards.
- Light enough that nobody notices it on an 8 GB Orin Nano.
- Released as artifacts: binaries, a Debian package and a container image.
- Public repository, built and released by GitHub Actions.

## Non-goals

- Setting up Prometheus or Grafana, dashboards, alerts or recording rules.
- Generic host metrics: CPU, memory, disk, network and CPU frequencies. Those
  come from node_exporter, which runs next to this exporter.
- Non-Jetson machines (x86 servers, discrete NVIDIA GPUs). NVIDIA's DCGM
  exporter covers those.
- Per-process metrics.
- Controlling the device: no fan control, power modes or jetson_clocks.
- Fleet deployment. Installing and updating the exporter is left to the
  package manager, the container runtime or the user's own tooling.

## Anti-goals

These would make it a failure even if it works:

- **Fake values.** If a value can't be read, the exporter publishes no sample
  for it, never 0. An existing jtop-based exporter published a GPU temperature
  of 0 where nvidia-smi said N/A.
- **Changing device state.** Reading a sensor must never wake the GPU, change a
  clock or need a service restart.
- **Needing root**, or a long-running helper daemon such as jtop's service.
- **Unbounded label values.** No process IDs or anything else that keeps
  creating new series.

## What we learned (prototype, 2026-12-09)

We ran jetson-stats (jtop) 7.3.0 with a third-party exporter on an Orin Nano
(L4T 39.2.2) and two AGX Thor developer kits (L4T 38.2.0 and 38.2.1), and read
sysfs on an AGX Orin (L4T 36.4.4) and a Thor T4000 module (L4T 38.4).
Findings:

- Every value we need is in sysfs, except the GPU load on Thor. Thor has no GPU
  load file; jtop and nvidia-smi get it from NVML. On an AGX Thor under a CUDA load,
  NVML said 96–98 % and matched nvidia-smi.
- On Orin, NVML and nvidia-smi report N/A for load, temperature and power.
  Sysfs is the only source there.
- Power-sensor rail names differ by board, and so does the rail that measures
  total input power.
- Some thermal zones return an error (EAGAIN) when read: the CV zones on AGX
  Orin, and the GPU zone on Thor while the GPU is idle and powered down. These
  are normal states, not failures.
- **Keeping NVML open keeps the Thor GPU awake.** Measured on an AGX
  Thor developer kit (2026-12-10), with nothing else using the GPU:

  | Situation | VDD_GPU | Total input (VIN) |
  |---|---|---|
  | jtop's service holding NVML open | 5.5 W | 25.2 W |
  | nothing using NVML | 0 W (GPU powered down) | 15.8 W |
  | a short nvidia-smi query every 15 s | 0 W | 15.7 W |

  The GPU powers down within about 15 s when nothing uses it. After that, its
  thermal zone returns EAGAIN. A single NVML query wakes it briefly: the zone
  was readable right after one nvidia-smi call and gone again 20 s later.
- The GPU power rail on Thor updates in slow steps (5.5 W idle, 26.7 W under
  load, the same in tegrastats). That's the sensor, not the reader.
- Cost of jtop plus that exporter on an AGX Thor at 5 s: about 1.8 % of one core and
  95 MB. A Go exporter that reads only when Prometheus collects should be well
  under 0.1 % and 10–20 MB (estimate, to be confirmed).

### Where each value comes from

| Value | Orin Nano (R39) | AGX Orin (R36) | AGX Thor (R38) |
|---|---|---|---|
| Thermal zones | `/sys/class/thermal/thermal_zone*/{type,temp}`: cpu, gpu, soc0–2, tj | same; cv0–2 give EAGAIN | tj, cpu, gpu, soc012, soc345; gpu gives EAGAIN while the GPU is powered down |
| Power rails | hwmon `ina3221`: VDD_IN, VDD_CPU_GPU_CV, VDD_SOC | two hwmon `ina3221`: VDD_GPU_SOC, VDD_CPU_CV, VIN_SYS_5V0 and more | hwmon `ina3221` (VDD_GPU, VDD_CPU_SOC_MSS, VIN_SYS_5V0) plus hwmon `ina238` (system input, `power1_input` in µW) |
| GPU load | `/sys/devices/platform/bus@0/17000000.gpu/load`, 0–1000 | same file | no file: NVML |
| GPU frequency | devfreq `17000000.gpu` | devfreq `17000000.gpu` | devfreq `gpu-gpc-0` |
| Engine clocks | devfreq: vic, nvdec, nvjpg (2), ofa | devfreq: nvenc, nvdec, nvjpg, vic, ofa | devfreq: gpu-nvd-0, vic |
| Fan | hwmon `pwmfan` (pwm1, 0–255), hwmon `pwm_tach` (rpm) | hwmon `pwmfan` | hwmon `pwmfan` |
| Board | `/proc/device-tree/model`, `/proc/device-tree/compatible`, `/etc/nv_tegra_release` | same | same |

On the ina3221, `in7_label` is "sum of shunt voltages", not a rail. Power per
rail is computed from volts × amps (`in*_input` mV, `curr*_input` mA). Only
the ina238 reports power directly.

## Approaches considered

1. **A Python exporter on jtop's API.** It would be small, and jtop already
   handles the board quirks. But jtop's client refuses a service of a different
   major.minor version. So the exporter would have to carry the same
   jetson-stats version as every device, which we don't control on vendor
   images. It also needs jtop's resident service (about 95 MB with the
   exporter), and jetson-stats is AGPL-3.0, so our exporter would be too.
2. **Forking the third-party exporter** (robertvandervoort/jetson-prom-exporter).
   It has the same jtop coupling, plus features we would remove: Bluetooth and
   network-peer checks, per-process metrics, nvidia-smi values reported as 0.
   It's a one-person project with no published image.
3. **Go, reading sysfs directly, with NVML for the Thor GPU (chosen).** It's one
   binary per architecture, with no runtime dependencies and no version
   coupling, our own choice of licence, and the language the team uses. The
   cost: we own the knowledge of where values live (mapped above), and new
   boards or JetPack releases may need an update from us.

Chosen: 3. Go is the team's language and suits the artifact goal; lowest
resource use confirmed the choice.

## Design

### Behaviour

- A single process that serves `/metrics` over HTTP. It reads the hardware
  when Prometheus collects, with no background polling, so its cost scales
  with the collection interval Prometheus uses.
- At start it discovers what the board has: thermal zones, hwmon devices by
  `name`, devfreq devices, the GPU load file, and whether NVML has a device.
  It reads them on every collection. Rediscovery is the builder's call; rails
  and zones don't change at runtime.
- Each collector (thermal, power, gpu, engines, fan, board) works on its own.
  One that fails doesn't stop the others. Each reports success through
  `jetson_collector_success{collector}` and its duration, like node_exporter.
- A value that can't be read (EAGAIN, missing file, NVML returns
  not-supported) gives no sample for that value. Expected states such as
  EAGAIN are not logged at every collection.
- NVML is used only where a GPU load file doesn't exist. It's loaded at runtime
  (`libnvidia-ml.so.1`). If the library isn't there, the exporter still runs
  without GPU load. It is never loaded on Orin.
- **NVML is never held open, and never used to wake the GPU.** Holding it
  open costs about 9 W on an idle Thor (see the measurements above). On each
  collection:
  1. If the GPU's thermal zone returns EAGAIN, the GPU is powered down. The
     exporter publishes `jetson_gpu_powered 0` and `jetson_gpu_load_ratio 0`,
     and doesn't touch NVML. A powered-down GPU really is at 0 %, so this is not
     a fake value.
  2. Otherwise it publishes `jetson_gpu_powered 1`. It then initialises NVML,
     reads the utilisation and shuts NVML down again in the same collection.
  3. If the board has no GPU thermal zone, it skips step 1. `jetson_gpu_powered`
     is then absent.

  On Orin the GPU load file is read directly and the same `jetson_gpu_powered`
  rule applies. The builder measures both on an AGX Thor: that a
  collection every 15 s keeps VDD_GPU at 0 W on an idle Thor, and that the
  init/shutdown cost per collection stays small.
- It runs as a normal user. Sysfs reads need no root. NVML needs access to the
  NVIDIA device nodes, which the `video`/`render` groups give on Jetson; the
  builder confirms that on Thor.

### Metrics

The prefix is `jetson_`. Units and suffixes follow Prometheus conventions:
`_celsius`, `_watts`, `_volts`, `_amperes`, `_hertz`, and `_ratio` for 0–1.

| Metric | Labels | Source |
|---|---|---|
| `jetson_info` (always 1) | `model`, `module` (part number, e.g. p3767-0005), `soc` (tegra234/tegra264), `l4t` | device tree, nv_tegra_release |
| `jetson_temperature_celsius` | `zone` (thermal zone type without `-thermal`) | thermal zones |
| `jetson_power_watts`, `jetson_power_volts`, `jetson_power_amperes` | `rail`, `sensor` (`ina3221`/`ina238`) | hwmon |
| `jetson_power_input_watts` | `rail` | the rail that measures total input, only when one is recognised: `VIN` (ina238 on Thor), `VDD_IN`, `POM_5V_IN`. The rail also stays in `jetson_power_watts`. AGX Orin has none, so this metric is absent there. No summed "total" is invented. |
| `jetson_gpu_powered` | | 0 when the GPU thermal zone returns EAGAIN, else 1; absent without a GPU zone (see Behaviour) |
| `jetson_gpu_load_ratio` | | GPU load file ÷ 1000, or NVML utilisation ÷ 100; 0 while the GPU is powered down |
| `jetson_gpu_frequency_hertz` | `state` (`current`, `min`, `max`) | devfreq of the GPU |
| `jetson_engine_frequency_hertz` | `engine` (e.g. `vic`, `nvdec`), `device` (the devfreq name) | devfreq other than the GPU |
| `jetson_fan_speed_ratio` | `fan` | pwm ÷ 255 |
| `jetson_fan_rpm` | `fan` | tachometer |
| `jetson_power_mode_info` | `mode` | nvpmodel status, if readable without root |
| `jetson_collector_success`, `jetson_collector_duration_seconds` | `collector` | exporter |
| `jetson_exporter_build_info` | `version`, `revision`, `goversion` | build |

Rails overlap. The input rail contains the others, and the rails don't cover
the whole board: on Thor, VIN measured 25 W while VIN_SYS_5V0 measured 6.6 W.
So summing `jetson_power_watts` never gives a total, and the README says so.
`VIN_SYS_5V0` is a sub-rail, not the input, on every board we checked
(inferred from the Thor numbers above).

No metrics for the memory bus (EMC) load in the first version: on the boards
we checked it needs debugfs, which needs root.

### Artifacts and release

- **Licence:** Apache-2.0 (decided 2026-12-10). Nothing comes from jetson-stats.
- **Binaries** for `linux/arm64` (Jetson) and `linux/amd64`. The amd64 build is
  for development and tests against recorded sysfs; on a non-Jetson it serves
  only `jetson_exporter_build_info`.
- **Debian package (arm64)** for Ubuntu 22.04 (L4T 36) and 24.04 (L4T 38/39):
  the binary, a systemd unit and a system user. The install script adds the
  user to `video` and `render` where those groups exist. On vendor images without
  them it prints a warning: everything except Thor GPU load still works, and the
  README explains how to grant NVML access. Installing the package starts the
  service.
- **Container image** on GHCR, multi-arch. Running it needs `/sys` read-only
  (the default in Docker) and, on Thor, NVML through the NVIDIA container
  runtime or CDI. `pid: host` is not needed.
- **Releases** are tag-driven in GitHub Actions: tests on every pull request,
  artifacts on a tag. The workflows authenticate only with the repository's
  own `GITHUB_TOKEN`, which can publish GitHub releases and GHCR images.
  No other CI system or credential is involved.
- **Installing** is per device, with the .deb or the image. A short README
  section covers both.

### Testing

- **Unit tests against recorded sysfs trees.** A capture script copies the
  relevant files (thermal, hwmon, devfreq, GPU load, device tree, nv_tegra_release)
  from a device into a fixture directory. The exporter takes a sysfs root (and
  `/proc`, `/etc` roots) as a flag so tests point it at a fixture. Fixtures
  come from at least: Orin Nano R39, AGX Orin R36 and Thor R38. Expected output per fixture
  is a golden `/metrics` file.
- **The fixtures are public**, so the capture script copies only the files the
  exporter reads. It replaces serial numbers, such as `serial-number` in the
  device tree, with a fixed placeholder. Fixtures are named after the board
  and L4T version (e.g. `orin-nano-r39.2.2`), never after a device's hostname,
  site or IP address.
- **Cases the fixtures must include:** a thermal zone returning EAGAIN, the ina3221
  "sum of shunt voltages" channel, a board without an input rail, and an empty
  or unreadable GPU load file.
- **NVML** sits behind a small interface with a fake for tests.
- **Check on real devices** before the first release: compare with jtop on the
  prototype devices. Run a CUDA load on an AGX Thor and confirm GPU load
  follows it. Measure CPU and
  memory at a 15 s collection interval.
- **Gate for the first release:** fixtures and the device check pass on Orin
  Nano (R39), AGX Orin (R36) and the Thor developer kit (R38). The device
  check includes the idle-Thor power test above. At a 15 s interval the exporter
  must use at most 0.5 % of one core, and at most 30 MB of memory on Orin or 50 MB on Thor. Thor loads NVML,
  which alone adds about 25 MB (decided 2026-12-10, after the device check measured 41 MB on an AGX Thor).
  The Thor T4000 module doesn't block the first release.

## Left to the builder

- Repository layout, Go module path, flag names, logging.
- The default port. It must not clash with node_exporter (9100). Pick a free
  one from the Prometheus default port allocations list and register it.
- Whether to use NVIDIA's go-nvml (cgo) or load NVML without cgo. Prefer the
  option that keeps cross-compiling simple. Native arm64 runners are the fallback.
- Release tooling (e.g. GoReleaser).
- How devfreq names map to `engine` labels: lowercase, dropping the address
  prefix (`15340000.vic` → `vic`, `gpu-nvd-0` → `nvd`). Keep `device` as the
  raw name.
- Whether the capture script also goes in the repository for other users to
  contribute fixtures (recommended).

## Decisions

- GitHub organisation and name: `raidyn-ai/jetson_exporter`. Go module
  `github.com/raidyn-ai/jetson_exporter`, image `ghcr.io/raidyn-ai/jetson_exporter`.
- Licence: Apache-2.0.

## Later

- Thor T4000 module (L4T 38.4): record a fixture.
