# The static libidn2 probe needs its libunistring dependency, and t_acl omits
# the snprintf fallback selected by configure. Keep IDN and the ACL checks.
# The Linux tests must also account for unavailable GIDs and LD_PRELOAD.
# Remove each workaround when the upstream probe or test supports this setup.
{
  lib,
  libunistring,
  stdenv,
}:
rsync:

rsync.overrideAttrs (old: {
  buildInputs = old.buildInputs ++ [ libunistring ];
  env = (old.env or { }) // {
    LIBS = "-lunistring";
  };
  postPatch = (old.postPatch or "") + ''
    substituteInPlace Makefile.in \
      --replace-fail 'T_ACL_OBJ = t_acl.o lib/acl.o' 'T_ACL_OBJ = t_acl.o lib/acl.o lib/snprintf.o'
  '';
  preCheck =
    old.preCheck
    + lib.optionalString stdenv.hostPlatform.isLinux ''
      # A static executable cannot load the test's fault-injection library.
      export RSYNC_EXCLUDE="$RSYNC_EXCLUDE,hardlinks-emlink-recovery"
      # Some Nix user namespaces report unmapped supplementary GIDs as usable.
      groupProbe=$(mktemp)
      for gid in $(id -G); do
        if ! chgrp "$gid" "$groupProbe"; then
          export RSYNC_EXCLUDE="$RSYNC_EXCLUDE,chgrp,daemon-groupmap-wild,ownership-depth"
          break
        fi
      done
      rm "$groupProbe"
    '';
})
