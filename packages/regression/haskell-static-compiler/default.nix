# Darwin static/native GHC share an unprefixed command name, so PATH can select
# the native dynamic compiler and Cabal requests missing dynamic interfaces for TH.
# Select the target compiler explicitly; remove when nixpkgs does this itself.
{ haskellPackages }:
haskellPackages.extend (
  self: super: {
    mkDerivation =
      args:
      super.mkDerivation (
        args
        // {
          configureFlags = (args.configureFlags or [ ]) ++ [
            "--with-ghc=${self.ghc}/bin/ghc"
            "--with-ghc-pkg=${self.ghc}/bin/ghc-pkg"
          ];
        }
      );
  }
)
