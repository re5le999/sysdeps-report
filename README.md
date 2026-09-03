# sysdeps-report

`sysdeps` walks a directory tree, reads the dynamic section of every executable ELF file it finds, and reports the shared libraries each one links against. It is meant for build output directories where a binary works on the build host but fails on a target image.

go build -o sysdeps .
./sysdeps bin/ --missing-only

## What it does

- Walks the tree with filepath.WalkDir; only regular, executable, non-empty files are opened.
- Reads DT_NEEDED entries through debug/elf, so there is no ldd subprocess and no cgo.
- Resolves each name against --lib-path, then LD_LIBRARY_PATH, then the usual /lib and /usr/lib locations.
- --missing-only drops libraries that resolved and keeps the report short.
- --rules-url fetches a JSON ignore list over HTTP, with a ten second timeout and a 1 MiB body cap.
- --json prints the same data as a structured document.

## Exit codes

| code | meaning |
| ---- | ------- |
| 0 | every linked library resolved |
| 1 | at least one library is missing |
| 2 | bad flags, unreadable tree, or a failed rules fetch |

## Caveats

- ld.so.conf and ld.so.cache are not parsed; pass extra directories with --lib-path when libraries live somewhere unusual.
- Symlinks are skipped because the walk only inspects regular files.
- Only ELF is understood. Mach-O and PE files are ignored, and statically linked binaries produce no entries.
- The rules endpoint is trusted input; there is no signature check.

## Tests

go test ./...
