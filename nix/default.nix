# nix/default.nix
#
# Every flake output for one system. flake.nix calls this once per system.
#
# The files under nix/ do not import each other. Each one is a function
# whose argument list names what it needs, and `call` supplies those
# arguments from `scope`:
#
#   { pkgs, versions, mkGoCheck }:   # a file asks for three things
#   call ./that-file.nix { }         # and gets them from `scope`
#
# A misspelt or missing name stops evaluation with the file and line.
# nix/README.md ("How the Nix code fits together") has the recipes.
#
# `microvm` is the microvm.nix flake, and `guest` the scope of the Linux
# system a VM boots here (nix/vm). Both are optional, for the expressions
# outside the flake: without them there is no `ilnp-vm`.
{
  pkgs,
  src,
  microvm ? null,
  guest ? null,
}:

let
  inherit (pkgs) lib;
  inherit (pkgs.stdenv.hostPlatform) isLinux isDarwin isx86_64;

  # `callWith extra` is `call` with more names in reach, for a directory
  # that shares values among its own files (nix/microvms).
  callWith = extra: lib.callPackageWith (scope // extra);
  call = callWith { };

  scope = {
    inherit
      pkgs
      lib
      src
      call
      callWith
      microvm
      ;
    guest = if guest != null then guest else scope;

    # What this system can run. A module leaves out what does not work here.
    host = {
      inherit isLinux isDarwin;
      # The handover guests use the x86_64 serial console and PCI topology,
      # and the lab runs them under KVM.
      kvm = isLinux && isx86_64;
    };

    # Pins: tool versions, and the upstream sources the patch series apply to.
    versions = call ./versions.nix { };
    pins = lib.importJSON ../upstream/pins.json;
    fetchPin = key: pkgs.fetchurl { inherit (scope.pins.${key}) url hash; };

    # Builders.
    goSrc = call ./lib/goSource.nix { };
    goModules = call ./lib/goModules.nix { };
    mkGoBinary = call ./lib/mkGoBinary.nix { };
    mkLoggedCheck = call ./lib/mkLoggedCheck.nix { };
    mkGoCheck = call ./lib/mkGoCheck.nix { };

    # Modules. Each returns { packages, checks, apps }, all three optional,
    # and may export more for the other modules to use.
    binaries = call ./binaries.nix { };
    staticChecks = call ./checks { };
    goTests = call ./tests { };
    fuzzAll = call ./fuzz-all.nix { };
    tools = call ./apps { };
    cross = call ./cross.nix { };
    upstream = call ./upstream { };
    kernel = call ./kernel { };
    lab = call ./microvms { };
    vm = call ./vm { };
  };

  modules = with scope; [
    binaries
    staticChecks
    goTests
    fuzzAll
    tools
    cross
    upstream
    kernel
    lab
    vm
  ];

  # One output set from every module. Two modules using the same name is an
  # error, where `//` would let the later one win without a word.
  collect =
    output:
    lib.foldl' (
      merged: outputs:
      let
        clash = lib.attrNames (lib.intersectAttrs merged outputs);
      in
      if clash == [ ] then
        merged // outputs
      else
        throw "nix/default.nix: two modules define ${output}.${lib.head clash}"
    ) { } (lib.catAttrs output modules);

  mkApp = name: drv: {
    type = "app";
    program = lib.getExe drv;
    meta.description = drv.meta.description or "ilnp-go ${name}";
  };
in
{
  packages = collect "packages";
  checks = collect "checks";
  apps = lib.mapAttrs mkApp (collect "apps");
  devShells.default = call ./devshell.nix { };
  formatter = scope.versions.nixfmt;

  # For expressions outside the flake (nix/kernel/development.nix).
  inherit scope;
}
