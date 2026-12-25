{ pkgs }:
let
  pins = builtins.fromJSON (builtins.readFile ../../upstream/pins.json);
  source = key: pkgs.fetchurl { inherit (pins.${key}) url hash; };
in
pkgs.runCommand "ilnp-baselines"
  {
    nativeBuildInputs = [
      pkgs.gitMinimal
      pkgs.patch
    ];
  }
  ''
    mkdir base reference libc "$out"
    tar xf ${source "linux"} -O linux-7.4/Makefile > "$out/Makefile"
    grep -qx 'VERSION = 7' "$out/Makefile"
    grep -qx 'PATCHLEVEL = 4' "$out/Makefile"
    unpack() {
      tar xf "$1" -C "$2" --strip-components=1 --wildcards '*/include/*' '*/net/*'
    }
    unpack ${source "linux-base"} base
    unpack ${source "linux-reference"} reference
    for dir in include net; do
      git diff --no-index --numstat "base/$dir" "reference/$dir" >> "$out/inventory" || test "$?" = 1
    done
    diff -u ${../../upstream/linux-4.9.52.numstat} "$out/inventory"
    tar xf ${source "glibc-base"} -C libc --strip-components=1
    tar xOf ${source "glibc-reference"} --wildcards '*/ilnp-glibc-1-patch_for_glibc2.24.patch' > original.patch
    # The GNU release already contains the result of the sixth hosts hunk.
    test "$(sed -n '478p' libc/nss/nss_files/files-hosts.c)" = '      *herrnop = NO_DATA;'
    tr -d '\r' < original.patch | sed '/^@@ -475,7 +666,7 @@$/,+7d' > "$out/glibc.patch"
    patch -d libc -p1 --fuzz=0 < "$out/glibc.patch"
    grep -q 'define NETLINK_ILNP 22' libc/nss/nss_files/files-hosts.c
  ''
