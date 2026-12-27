# nix/kernel/series.nix
#
# The reviewed Linux patch series (upstream/patches/linux), in order. The
# series file, the checksums and the Linux commit mapping must agree line
# by line; evaluation stops if they do not.
#
# Returns a list of { name, patch }, the shape buildLinux's kernelPatches
# takes.
{ lib }:
let
  dir = ../../upstream/patches/linux;
  lines = name: lib.splitString "\n" (lib.removeSuffix "\n" (builtins.readFile (dir + "/${name}")));
  series = lines "series";
  sums = lines "SHA256SUMS";
  commits = lines "commits";
  item =
    index: name:
    let
      patch = dir + "/${name}";
      hash = builtins.hashFile "sha256" patch;
      commit = builtins.elemAt commits index;
    in
    assert lib.assertMsg (
      builtins.match "[0-9]{4}\\.patch" name != null
      && builtins.elemAt sums index == "${hash}  ${name}"
      && lib.hasPrefix "From ${commit} " (builtins.readFile patch)
    ) "Invalid ILNP patch, digest or commit at ${name}";
    {
      inherit name patch;
    };
in
assert series != [ ] && series == lib.unique series;
assert
  builtins.length series == builtins.length commits && builtins.length series == builtins.length sums;
lib.imap0 item series
