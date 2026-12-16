# Built by GoReleaser (dockers_v2), which puts each platform's binary in <os>/<arch>/.
# A glibc base, not scratch: NVML is loaded with dlopen at runtime.
FROM gcr.io/distroless/base-debian12:nonroot
ARG TARGETPLATFORM
COPY ${TARGETPLATFORM}/jetson_exporter /usr/bin/jetson_exporter
EXPOSE 10065
# With --runtime nvidia, these make the NVIDIA runtime mount libnvidia-ml into the container
# (only the GPU load on Thor needs it). The runtime registers the library with ldconfig, but
# distroless has no ld.so.conf, so dlopen only finds it through LD_LIBRARY_PATH.
ENV NVIDIA_VISIBLE_DEVICES=all \
    NVIDIA_DRIVER_CAPABILITIES=utility \
    LD_LIBRARY_PATH=/usr/lib/aarch64-linux-gnu/nvidia
# Mount the host's / at /host (read-only): sysfs, /etc/nv_tegra_release and the nvpmodel status live there.
ENTRYPOINT ["/usr/bin/jetson_exporter", "--path.root=/host"]
