# previous

Identical to upstream (2026-12-25).

## Known

- Doesn't build on the legacy runners: SDL3 is `known_fail` there. On 10.6 it
  stops earlier, at subversion 1.15.0 (`macos_keychain.c`: undeclared `kSecClass`
  and others; seen 2026-12-25).
