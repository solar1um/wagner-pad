#!/bin/bash
# Builds wagnerpad.bin (GoldHEN payload) with the OpenOrbis PS4 toolchain.
# Usage: OO_PS4_TOOLCHAIN=/path/to/PS4Toolchain ./build.sh
set -e
TC=${OO_PS4_TOOLCHAIN:?set OO_PS4_TOOLCHAIN}
D=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$D/obj" "$D/../bin"
CF="--target=x86_64-pc-freebsd12-elf -fPIC -funwind-tables -fno-delete-null-pointer-checks -c -Wall -isysroot $TC -isystem $TC/include -isystem $TC/include/orbis/_types -I$D/include -I$D/common_include -D__PS4__ -D__ORBIS__"
OBJS=""
for n in daemon_syscalls main vpad usb_driver config log controller_detect translator generic_hid bt_driver; do
  clang $CF -o "$D/obj/$n.o" "$D/src/$n.c"
  OBJS="$OBJS $D/obj/$n.o"
done
ld.lld -m elf_x86_64 -pie --script "$TC/link.x" --eh-frame-hdr -L"$TC/lib" -o "$D/../bin/wagnerpad.bin" $OBJS -lc -lkernel
echo "built bin/wagnerpad.bin"
