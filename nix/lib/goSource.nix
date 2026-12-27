# nix/lib/goSource.nix
#
# The repository without the files no Go build or test reads: Markdown and
# Nix outside testdata/, nix/, docs/, upstream/, correspondence/, the flake
# lock, build/ and result links. Derivations built from it stay cached
# across docs-, correspondence- or Nix-only changes. Repo-wide checks
# (nix-fmt, statix, deadnix) keep the full `src`.
#
# Returns the filtered source tree.
{ lib, src }:
let
  root = toString src;
  topLevel = [
    "flake.lock"
    "docs"
    "nix"
    "upstream"
    "build"
    ".git"
    ".github"
    "correspondence"
  ];
  keep =
    path: type:
    let
      rel = lib.removePrefix "${root}/" (toString path);
      base = baseNameOf rel;
      inTestdata = lib.hasPrefix "testdata/" rel || lib.hasInfix "/testdata/" rel;
    in
    !(
      builtins.elem rel topLevel
      || (!(lib.hasInfix "/" rel) && lib.hasPrefix "result" base)
      || (type != "directory" && !inTestdata && (lib.hasSuffix ".md" base || lib.hasSuffix ".nix" base))
    );
in
lib.cleanSourceWith {
  inherit src;
  filter = keep;
  name = "ilnp-go-source";
}
