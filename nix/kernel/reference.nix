# nix/kernel/reference.nix
#
# `handover-reference`: the published ILNP kernel (4.9.52) and glibc 2.24,
# extracted from their Debian packages without executing maintainer scripts,
# and ./reference.c linked against that glibc.
#
# Returns a derivation with bzImage, config, and guest/ (the probe, the
# libraries and the virtio modules a reference guest loads).
{ pkgs, fetchPin }:

pkgs.stdenv.mkDerivation {
  pname = "ilnp-reference";
  version = "4.9.52";
  dontUnpack = true;
  dontFixup = true;
  buildPhase = ''
    set -eo pipefail
    unpack() {
      tar xOf "$1" --wildcards '*/*deb_pkgs.tar.xz' | tar xJf - --strip-components=1 --wildcards "*/$2"
    }
    unpack ${fetchPin "linux-reference"} 'linux-image-*_amd64.deb'
    unpack ${fetchPin "glibc-reference"} 'libc6*_amd64.deb'
    for file in linux-image-*.deb libc6_*.deb libc6-dev_*.deb; do
      ar p "$file" data.tar.xz | tar xJf -
    done
    # Link against the reference startup objects and libc. The Nix compiler
    # wrapper would otherwise embed the build host's glibc and interpreter.
    lib=lib/x86_64-linux-gnu
    dev=usr/lib/x86_64-linux-gnu
    ${pkgs.stdenv.cc.cc}/bin/gcc -std=gnu11 -O2 -Wall -Werror -fno-pie -nostdinc \
      -isystem "usr/include/x86_64-linux-gnu" -isystem usr/include \
      -isystem "$(${pkgs.stdenv.cc.cc}/bin/gcc -print-file-name=include)" \
      -isystem ${pkgs.linuxHeaders}/include -c ${./reference.c} -o probe.o
    ld -o probe -dynamic-linker /reference/ld-2.24-ilnp-1.3.so "$dev/crt1.o" "$dev/crti.o" \
      probe.o "$lib/libc-2.24-ilnp-1.3.so" "$lib/ld-2.24-ilnp-1.3.so" "$dev/libc_nonshared.a" "$dev/crtn.o"
  '';
  installPhase = ''
    mkdir -p "$out/guest"
    cp boot/vmlinuz-* "$out/bzImage"
    cp boot/config-* "$out/config"
    cp probe "$lib/ld-2.24-ilnp-1.3.so" "$lib/libc-2.24-ilnp-1.3.so" "$lib/libnss_files-2.24-ilnp-1.3.so" "$out/guest/"
    ln -s libc-2.24-ilnp-1.3.so "$out/guest/libc.so.6"
    ln -s libnss_files-2.24-ilnp-1.3.so "$out/guest/libnss_files.so.2"
    cp lib/modules/*/kernel/drivers/virtio/{virtio,virtio_ring,virtio_pci}.ko \
       lib/modules/*/kernel/drivers/net/virtio_net.ko "$out/guest/"
  '';
}
