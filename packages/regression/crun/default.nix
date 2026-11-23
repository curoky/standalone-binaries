# crun — reduced musl-static feature set.
#
# Why local:
# 1. libkrun and systemd support pull in elfutils/systemd dependencies marked
#    unsupported on static hosts, so stock evaluation cannot complete.
# 2. The rootless, namespace and cgroup tests require kernel facilities the
#    cross-build sandbox cannot exercise; the suite currently fails in bulk.
# 3. The remaining runtime uses libcap, libseccomp, json-c and argp and is linked
#    with crun's all-static mode.
#
# Re-enable each feature and the checks independently when its static path is
# supported.
{
  libcap,
  libseccomp,
  json_c,
  argp-standalone,
  crun,
}:

(crun.override {
  withLibkrun = false;
  withLibkrunSEV = false;
}).overrideAttrs
  (oldAttrs: rec {
    propagatedBuildInputs = [ ];
    buildInputs = [
      libcap
      libseccomp
      json_c
      argp-standalone
    ];
    env = {
      NIX_LDFLAGS = "";
      CFLAGS = "-static";
      LDFLAGS = "-static";
      CRUN_LDFLAGS = "-all-static";
    };
    configureFlags = [
      "--enable-static"
      "--disable-systemd"
    ];

    doCheck = false;
  })
