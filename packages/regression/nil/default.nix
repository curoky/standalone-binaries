# nixpkgs embeds an absolute nixfmt store path, breaking relocated formatting.
# Restore nil's upstream PATH-based default; install standalone nixfmt separately.
# Remove when the stock package preserves a relocatable default formatter.
{ nil, buildPackages }:
nil.overrideAttrs (old: {
  env = builtins.removeAttrs old.env [ "CFG_DEFAULT_FORMATTER" ];
  nativeInstallCheckInputs = (old.nativeInstallCheckInputs or [ ]) ++ [ buildPackages.nodejs ];
  doInstallCheck = true;
  installCheckPhase = ''
    runHook preInstallCheck
    node ${./formatting-test.mjs} "$out/bin/nil"
    runHook postInstallCheck
  '';
})
