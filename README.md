# Wagner Pad

**Use the GameSir G7 Pro on a jailbroken PS4 (GoldHEN) — wireless, through its 2.4G dongle, no adapter.**

Wagner Pad is a small background program (payload) for GoldHEN. It reads the GameSir 2.4G dongle and
turns it into a virtual DualShock 4, so the PS4 menu and games see a normal PS4 controller.
It starts automatically every time GoldHEN loads.

Tested on: PS4 Pro, firmware 12.52, GoldHEN 2.4b18.10, GameSir G7 Pro + its 2.4G dongle.

---

## What you need

- A PS4 / PS4 Pro with **GoldHEN 2.4b18.10 or newer** (older versions can't auto-start payloads)
- GameSir G7 Pro and **its 2.4G dongle**
- A Windows PC or a Mac on the same network as the PS4

## Install (1 minute)

1. **On the PS4:** load GoldHEN and turn on its FTP server
   *(GoldHEN → Settings → Server Settings → FTP Server)*.
2. **On the PC/Mac:** download the installer from the [download](download) folder and run it.
   - **Windows:** download [WagnerPad-Installer-windows-amd64.exe](https://github.com/solar1um/wagner-pad/raw/main/download/WagnerPad-Installer-windows-amd64.exe) and double-click it.
     If Windows SmartScreen shows a warning: *More info → Run anyway*.
   - **Mac:** open Terminal and paste:
     ```
     curl -L -o wagnerpad https://github.com/solar1um/wagner-pad/raw/main/download/WagnerPad-Installer-darwin-arm64 && chmod +x wagnerpad && ./wagnerpad
     ```
     *(Intel Mac: replace `darwin-arm64` with `darwin-amd64`. Linux: use `linux-amd64` or `linux-arm64`.)*
     If macOS asks to let Terminal find devices on your local network, click **Allow**.
3. The installer finds the PS4 by itself, copies the files, enables auto-start and starts Wagner Pad.
   You will see **"Wagner Pad v1.0 activated"** on the TV.
4. Plug the GameSir **2.4G dongle** into the PS4, set the controller switch to **2.4G** and press **Home**.
5. When the PS4 asks **"Who is using this controller?"**, pick your user with **A**.

Done. From now on it starts by itself whenever GoldHEN loads.

## Button layout

| GameSir | PS4 |
|---|---|
| A / B / X / Y | ✕ / ○ / □ / △ |
| LB / RB | L1 / R1 |
| LT / RT | L2 / R2 (analog) |
| View | Share |
| Menu | Options |
| L3 / R3 | L3 / R3 |
| Home | PS |
| View + Menu | Touchpad click |

## Troubleshooting

- **No "Wagner Pad activated" notification:** restart the PS4 and load GoldHEN again.
  Make sure you have GoldHEN 2.4b18.10 or newer.
- **Installer can't find the PS4:** check that GoldHEN's FTP server is on, then run the installer with
  the PS4 IP, e.g. `WagnerPad-Installer-windows-amd64.exe 192.168.1.50`.
- **Controller connected but nothing happens:** press Home and pick your user.
  If it still does nothing, unplug the dongle for 3 seconds and plug it back.
- **Buttons are mixed up in one game** (some fighting games, e.g. Mortal Kombat 11): those games read USB
  pads directly. The Wagner Pad GoldHEN plugin hides the dongle from them — make sure
  `/data/GoldHEN/plugins/wagnerpad.prx` is listed under `[default]` in `/data/GoldHEN/plugins.ini`
  (the installer does this) and restart the game.

## Uninstall

Run the installer with `--uninstall` (e.g. `./wagnerpad --uninstall`), then restart the PS4.

## How it works

- `wagnerpad.bin` — GoldHEN payload (daemon). Started by GoldHEN's `[AutoRun]` in `/data/GoldHEN/payloads.ini`.
  The G7 Pro dongle shows up on the PS4 as a generic USB HID gamepad (`3537:1022`); the daemon reads it
  and feeds a virtual DualShock 4.
- `wagnerpad.prx` — GoldHEN plugin, loaded into games. It only hides GameSir USB devices from the
  game's own USB scan, so games that support "legacy" USB pads don't read the dongle with the wrong layout.
- `installer/` — the installer (Go). Uses GoldHEN's FTP server (port 2121) and BinLoader (port 9090).

## Credits

- Daemon based on [OneFamily](https://github.com/ChiricoG/OneFamily) (MIT).
- Plugin built with the [GoldHEN Plugins SDK](https://github.com/GoldHEN/GoldHEN_Plugins_SDK) (MIT)
  and the [OpenOrbis toolchain](https://github.com/OpenOrbis/OpenOrbis-PS4-Toolchain).

Wagner Pad does not include or help with pirated software. Use it with your own games.

## Building from source

- Daemon: `OO_PS4_TOOLCHAIN=/path/to/PS4Toolchain daemon/build.sh` → `bin/wagnerpad.bin`
- Plugin: `cd plugin && make OO_PS4_TOOLCHAIN=... GOLDHEN_SDK=...` → `bin/wagnerpad.prx`
- Installer: copy both files into `installer/files/`, then `installer/build.sh` → `dist/`
