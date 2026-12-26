# gpgme — reduced GnuPG closure for musl-static.
#
# Why local:
# 1. Stock GPGME pulls in full GnuPG. Although nixpkgs#569524 fixed OpenLDAP's
#    static Cyrus SASL linking on master, full GnuPG still fails under
#    pkgsStatic because pcsclite 2.5.4 does not produce its `doc` output and
#    gnutls 3.8.14 fails `disallowedReferences = [ leancrypto ]`.
# 2. With gnupgMinimal, GPGME's `tests/gpg` checks fail because gnupgMinimal
#    omits `gpg-agent`.
# 3. The override supplies nixpkgs' minimal, GUI-free GnuPG variant and disables
#    checks until full GnuPG builds cleanly under musl-static.
#
# Regress the dependency reduction and checks independently when stock supports
# them under musl-static.
{
  gnupgMinimal,
  gpgme,
}:
(gpgme.override {
  gnupg = gnupgMinimal;
}).overrideAttrs
  (_: {
    doCheck = false;
  })
