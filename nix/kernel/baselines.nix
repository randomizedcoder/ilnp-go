# nix/kernel/baselines.nix
#
# `handover-baselines`: checks the pinned sources against what this
# repository records about them. The Linux pin is 7.4; the diff between the
# 4.9.52 base and the published ILNP tree matches
# upstream/linux-4.9.52.numstat; the published glibc patch applies to the
# glibc 2.24 release.
#
# Returns a derivation holding the inventory and the cleaned glibc patch.
{ pkgs, fetchPin }:

pkgs.runCommand "ilnp-baselines"
  {
    nativeBuildInputs = [
      pkgs.gitMinimal
      pkgs.patch
    ];
  }
  ''
    mkdir base reference libc "$out"
    tar xf ${fetchPin "linux"} -O linux-7.4/Makefile > "$out/Makefile"
    grep -qx 'VERSION = 7' "$out/Makefile"
    grep -qx 'PATCHLEVEL = 4' "$out/Makefile"
    unpack() {
      tar xf "$1" -C "$2" --strip-components=1 --wildcards '*/include/*' '*/net/*'
    }
    unpack ${fetchPin "linux-base"} base
    unpack ${fetchPin "linux-reference"} reference
    for dir in include net; do
      git diff --no-index --numstat "base/$dir" "reference/$dir" >> "$out/inventory" || test "$?" = 1
    done
    diff -u ${../../upstream/linux-4.9.52.numstat} "$out/inventory"
    tar xf ${fetchPin "glibc-base"} -C libc --strip-components=1
    tar xOf ${fetchPin "glibc-reference"} --wildcards '*/ilnp-glibc-1-patch_for_glibc2.24.patch' > original.patch
    # The GNU release already contains the result of the sixth hosts hunk.
    test "$(sed -n '478p' libc/nss/nss_files/files-hosts.c)" = '      *herrnop = NO_DATA;'
    tr -d '\r' < original.patch | sed '/^@@ -475,7 +666,7 @@$/,+7d' > "$out/glibc.patch"
    patch -d libc -p1 --fuzz=0 < "$out/glibc.patch"
    grep -q 'define NETLINK_ILNP 22' libc/nss/nss_files/files-hosts.c
  ''
