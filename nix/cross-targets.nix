# nix/cross-targets.nix
#
# The cross targets. Each name becomes `ilnp-go-<name>`, `cross-vet-<name>`
# and, where `emulator` is set, `test-go-unit-<name>`.
#
#   goos, goarch  what the pinned Go compiles for
#   emulator      the qemu-user binary that runs the target's test binaries
#                 on a Linux host; null when there is none
#
{
  # The xdp2 example architecture.
  linux-riscv64 = {
    goos = "linux";
    goarch = "riscv64";
    emulator = "qemu-riscv64";
  };
  linux-arm64 = {
    goos = "linux";
    goarch = "arm64";
    emulator = "qemu-aarch64";
  };
  # Big-endian: a codec that reads the host byte order fails here.
  linux-s390x = {
    goos = "linux";
    goarch = "s390x";
    emulator = "qemu-s390x";
  };
  # A macOS build break shows on a Linux host. qemu-user runs Linux
  # binaries only.
  darwin-arm64 = {
    goos = "darwin";
    goarch = "arm64";
    emulator = null;
  };
}
