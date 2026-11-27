// Wagner Pad plugin for GoldHEN
//
// Some games (mostly fighting games, e.g. Mortal Kombat 11) support "legacy" USB pads by reading
// USB HID devices directly through libSceUsbd, using a fixed DirectInput button layout.
// They pick up the GameSir 2.4G dongle that way and mix its raw input (B = Cross, RT = Options,
// Y = L1 ...) with the correct input coming from the Wagner Pad daemon's virtual DualShock 4.
//
// This plugin hides GameSir USB devices (VID 0x3537) from the game's own USB device list,
// so the game only sees the virtual DualShock 4. Nothing else is touched.

#include <stdint.h>
#include <stdarg.h>
#include <stdio.h>
#include <string.h>
#include <sys/types.h>
#include <orbis/libkernel.h>
#include <GoldHEN.h>
#include <Detour.h>
#include <Utilities.h>
#include <Syscall.h>

#define attr_module_hidden __attribute__((weak)) __attribute__((visibility("hidden")))
#define attr_public __attribute__((visibility("default")))

attr_public const char* g_pluginName = "wagnerpad";
attr_public const char* g_pluginDesc = "Wagner Pad: hide GameSir dongle from games' own USB scan";
attr_public const char* g_pluginAuth = "Wagner Pad";
attr_public uint32_t g_pluginVersion = 0x00000100;  // 1.00

#define GAMESIR_VID 0x3537

typedef struct {
    uint8_t bLength, bDescriptorType;
    uint16_t bcdUSB;
    uint8_t bDeviceClass, bDeviceSubClass, bDeviceProtocol, bMaxPacketSize0;
    uint16_t idVendor, idProduct, bcdDevice;
    uint8_t iManufacturer, iProduct, iSerialNumber, bNumConfigurations;
} WpUsbDevDesc;

ssize_t (*sceUsbdGetDeviceList)(void*** list);
int (*sceUsbdGetDeviceDescriptor)(void* dev, WpUsbDevDesc* desc);
void (*sceUsbdUnrefDevice)(void* dev);
HOOK_INIT(sceUsbdGetDeviceList);

static int s_logfd = -1;
static int s_logged = 0;

static void wlog(const char* fmt, ...) {
    if (s_logged >= 20) return;
    s_logged++;
    char buf[200];
    va_list ap;
    va_start(ap, fmt);
    int n = vsnprintf(buf, sizeof(buf) - 1, fmt, ap);
    va_end(ap);
    if (n <= 0) return;
    if (n > (int)sizeof(buf) - 2) n = sizeof(buf) - 2;
    buf[n++] = '\n';
    if (s_logfd < 0) s_logfd = sceKernelOpen("/data/onefamily/wagnerpad_plugin.log", 0x1 | 0x200 | 0x8, 0666);
    if (s_logfd >= 0) sceKernelWrite(s_logfd, buf, n);
}

ssize_t sceUsbdGetDeviceList_hook(void*** list) {
    ssize_t n = HOOK_CONTINUE(sceUsbdGetDeviceList, ssize_t (*)(void***), list);
    { static int c = 0; if (c < 3) { c++; wlog("GetDeviceList -> %d", (int)n); } }
    if (n <= 0 || !list || !*list) return n;
    void** l = *list;
    ssize_t out = 0;
    for (ssize_t i = 0; i < n; i++) {
        WpUsbDevDesc dd;
        memset(&dd, 0, sizeof(dd));
        if (sceUsbdGetDeviceDescriptor && sceUsbdGetDeviceDescriptor(l[i], &dd) == 0 && dd.idVendor == GAMESIR_VID) {
            wlog("hidden %04x:%04x from the game", dd.idVendor, dd.idProduct);
            if (sceUsbdUnrefDevice) sceUsbdUnrefDevice(l[i]);
            continue;
        }
        l[out++] = l[i];
    }
    l[out] = NULL;
    return out;
}

int32_t attr_public plugin_load(int32_t argc, const char* argv[]) {
    int h = 0;
    char mod[256];
    snprintf(mod, sizeof(mod), "/%s/common/lib/%s", sceKernelGetFsSandboxRandomWord(), "libSceUsbd.sprx");
    sys_dynlib_load_prx(mod, &h);
    if (h <= 0) sys_dynlib_load_prx("libSceUsbd.sprx", &h);
    sys_dynlib_dlsym(h, "sceUsbdGetDeviceList", &sceUsbdGetDeviceList);
    sys_dynlib_dlsym(h, "sceUsbdGetDeviceDescriptor", &sceUsbdGetDeviceDescriptor);
    sys_dynlib_dlsym(h, "sceUsbdUnrefDevice", &sceUsbdUnrefDevice);
    wlog("loaded: usbd h=0x%x list=%p desc=%p", h, sceUsbdGetDeviceList, sceUsbdGetDeviceDescriptor);
    if (sceUsbdGetDeviceList && sceUsbdGetDeviceDescriptor) {
        HOOK32(sceUsbdGetDeviceList);
        wlog("hooked");
    }
    return 0;
}

int32_t attr_public plugin_unload(int32_t argc, const char* argv[]) {
    if (sceUsbdGetDeviceList && sceUsbdGetDeviceDescriptor) UNHOOK(sceUsbdGetDeviceList);
    if (s_logfd >= 0) sceKernelClose(s_logfd);
    return 0;
}

int32_t attr_module_hidden module_start(int64_t argc, const void* args) {
    return 0;
}

int32_t attr_module_hidden module_stop(int64_t argc, const void* args) {
    return 0;
}
