{
  description = "Standalone, portable prebuilt tool binaries built with Nix";

  inputs = {
    nixpkgs-master.url = "github:NixOS/nixpkgs/master";
    nixpkgs-staging.url = "github:NixOS/nixpkgs/staging";
    nixpkgs-unstable.url = "github:NixOS/nixpkgs/nixos-unstable";
    nixpkgs-2611.url = "github:NixOS/nixpkgs/nixos-26.11";
    nixpkgs-2605.url = "github:NixOS/nixpkgs/nixos-26.05";
    nixpkgs-2511.url = "github:NixOS/nixpkgs/nixos-25.11";
    nixpkgs-2505.url = "github:NixOS/nixpkgs/nixos-25.05";
    nixpkgs-2411.url = "github:NixOS/nixpkgs/nixos-24.11";
    nixpkgs-2405.url = "github:NixOS/nixpkgs/nixos-24.05";
    nixpkgs-2211.url = "github:NixOS/nixpkgs/nixos-22.11";
  };

  outputs =
    inputs:
    let
      lib = inputs.nixpkgs-unstable.lib;
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      channels = {
        master = inputs.nixpkgs-master;
        staging = inputs.nixpkgs-staging;
        unstable = inputs.nixpkgs-unstable;
        "26.11" = inputs.nixpkgs-2611;
        "26.05" = inputs.nixpkgs-2605;
        "25.11" = inputs.nixpkgs-2511;
        "25.05" = inputs.nixpkgs-2505;
        "24.11" = inputs.nixpkgs-2411;
        "24.05" = inputs.nixpkgs-2405;
        "22.11" = inputs.nixpkgs-2211;
      };
      pins = { };
      makeSystemOutputs = import ./lib/make-system-outputs.nix {
        inherit
          lib
          systems
          channels
          pins
          ;
      };
      perSystemOutputs = lib.genAttrs systems (system: makeSystemOutputs { inherit system; });
    in
    lib.genAttrs [
      "packages"
      "tarballs"
      "probe"
      "sources"
      "cacheRoots"
      "gcRoots"
      "intermediates"
      "checks"
    ] (name: lib.mapAttrs (_: outputs: outputs.${name}) perSystemOutputs)
    // {
      cross.aarch64-linux =
        (makeSystemOutputs {
          system = "aarch64-linux";
          buildSystem = "x86_64-linux";
        }).artifacts;
    };
}
