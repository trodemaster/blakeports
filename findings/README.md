# Findings

Write-ups of investigations done in blakeports CI: what was tested, the
evidence, and the conclusion. Each file stands on its own, so it stays useful
after the port or workaround it was written for is removed.

| File | Date | Topic |
|---|---|---|
| [broken-dependencies.md](broken-dependencies.md) | kept current | **Tracker**: every broken port that stops a maintained port from building, with its Trac ticket or the lack of one |
| [icu-libgcc-leopard.md](icu-libgcc-leopard.md) | 2026-11-01 | icu with clang-11-bootstrap links libgcc's libstdc++ on 10.5 without depending on libgcc |
| [leopard-netatalk-deps-worklist.md](leopard-netatalk-deps-worklist.md) | 2026-11-01 | Worklist: netatalk dependencies that need fixes on Leopard (libarchive, libevent, libgcrypt, python314) |
| [libarchive-gcc42-ice.md](libarchive-gcc42-ice.md) | 2026-11-01 | libarchive: Apple gcc-4.2 crashes compiling the pax writer on 10.5 (i386 and ppc) |
| [lima-tcc-sshd-csreq.md](lima-tcc-sshd-csreq.md) | 2026-11-26 | lima-devl B2: sshd Full Disk Access preset had a corrupt code requirement; macOS TCC pre-seeding notes |
