# Builds wagnerpad.prx (GoldHEN plugin).
# Needs: OO_PS4_TOOLCHAIN (OpenOrbis) and GOLDHEN_SDK (built GoldHEN_Plugins_SDK with libGoldHEN_Hook.a)
TOOLCHAIN := $(OO_PS4_TOOLCHAIN)
GH_SDK    := $(GOLDHEN_SDK)
CFLAGS    := --target=x86_64-pc-freebsd12-elf -fPIC -funwind-tables -c -Wall -isysroot $(TOOLCHAIN) -isystem $(TOOLCHAIN)/include -I$(GH_SDK)/include
LDFLAGS   := -m elf_x86_64 -pie --script $(TOOLCHAIN)/link.x -e _init --eh-frame-hdr -L$(TOOLCHAIN)/lib -L$(GH_SDK) -lSceLibcInternal -lGoldHEN_Hook -lkernel -lSceSysmodule

all: ../bin/wagnerpad.prx

build/main.o: source/main.c
	mkdir -p build
	clang $(CFLAGS) -o $@ $<

../bin/wagnerpad.prx: build/main.o
	mkdir -p ../bin
	ld.lld $(GH_SDK)/build/crtprx.o build/main.o -o build/wagnerpad.elf $(LDFLAGS)
	$(TOOLCHAIN)/bin/linux/create-fself -in=build/wagnerpad.elf -out=build/wagnerpad.oelf --lib=$@ --paid 0x3800000000000011

clean:
	rm -rf build ../bin/wagnerpad.prx
