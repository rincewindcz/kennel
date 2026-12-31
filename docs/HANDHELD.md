# Optional handheld integrations

These tools are separate from the launcher build. Use a user account for library scans and save transfers. Keep the generated catalog, save index, peer configuration, keys and local connection settings outside the source tree.

## Game details

Press X on a home entry. Details shows available metadata and a short description. Choose Game info to read the full text. With no metadata, Details uses the original description. No book entry is necessary.

The lookup is lazy. The file is in the Kennel configuration directory under metadata/SYSTEM.tsv. SYSTEM is the last component of the ROM directory, or of the artwork directory for a named entry. Rows have four tab-separated fields, in order.

1. Absolute ROM path, or absolute artwork path for an entry without a ROM path
2. Display title
3. Summary such as genre, studio, publisher, year and players
4. Description

Use UTF-8 and one line per record. The scanner writes both keys. A separate metadata provider can write this format without installing the scanner. Matching names alone cannot reliably separate releases.

### Library scanner

Build from tools/library with Go 1.23 or later. Run go test ./... before building. For the A23 use CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -o scan .

Copy scan and start.sh into ~/.config/kennel/scan-v1 and systems.json into its data subdirectory. Install tool.puppy under ~/.local/share/applications with the launcher in ~/ports/kennel. Select Tools Ã¢â€ â€™ Update game library. To run without network access, use sh ~/.config/kennel/scan-v1/start.sh offline.

The supplied systems.json describes folder names under ~/roms, Libretro system IDs, extensions, display names and optional locally trusted command templates. Leave templates empty for ordinary archive entries. The legacy named-entry importer reads an existing ga36-v1/games.puppy catalog. No personal catalogs are bundled.

Online mode requests Libretro databases and box images from GitHub. Requested image names may identify games. The tool preserves existing images and limits downloads to 100 attempts per run. Optional local data includes SYSTEM.rdb, SYSTEM.gz (gzip list of available box names), FOLDER.meta.gz (gzip JSON with descriptions by stem) and known.gz (gzip JSON mapping folder/stem to title). Availability varies. The scan log lives in ~/.config/kennel/library-scan.log. Move old generated guides outside the book folders only after checking the new details.

## Save synchronization

Use one trusted Syncthing share for in-game .srm saves only. Back up saves first. Pair each client separately and use compatible cores and ROM versions. No pairing or credentials are provisioned by Kennel.

1. Run the library scan. It generates ~/.config/kennel/save-index.tsv (system folder, tab, save filename). Filenames shared across systems are excluded. Keep the index private.
2. On the handheld, share only ~/.ga36-sync/Shared. Each save goes under ~/.config/retroarch/saves/SYSTEM/CORE. The bridge discovers a single core directory. For multiple cores, or before the first launch, set an explicit mapping in ~/.config/kennel/save-cores.tsv (core directory, tab, system). The sample is optional.
3. Run DRY_RUN=1 sh bridge.sh as the player. Review messages before running without DRY_RUN. Set SYNC_ROOT, SAVES_DIR, SAVE_INDEX or CORE_MAP to change paths. For the optional watcher, put the Syncthing executable, configured state directory and bridge.sh alongside watch.sh. It expects usb0 unless SYNC_INTERFACE is set.
4. On Windows, use a flat RetroArch save folder. Place the corresponding Syncthing share at Shared under the chosen hub root. Transfer a trusted copy of the index to the PC, run Import-Index.ps1 -Index PATH -Root HUB, then Bridge.ps1 -Root HUB -Saves SAVES. Reimport after library changes. The running Windows helper reloads a changed index on its next idle pass. Check bridge-status.txt under the hub root for its process ID and loaded count. Use -Once for a single pass.
5. Exit the game and let both peers finish before switching devices. Review conflicts, missing files, format size changes and ambiguous core folders manually. The bridge retains replaced versions. It does not merge simultaneous edits, synchronize emulator states, convert formats or handle console-specific memory cards.

Test with sh test.sh on Linux with RetroArch and Moonlight closed. It uses a temporary tree.

## GA36 USB experiment

The default goodluckOS platform profile is unchanged. Prefer its stock usb-mode.sh where supplied. The optional tools/ga36-usb backend is for firmware integrators on GA36-MB A23 running goodluckOS. Do not install it alongside a second gadget manager or use it on an RK3326 device based on shell branding.

The firmware must already have a working USB device controller, configfs g1 with c.1, ACM, a running FunctionFS MTP daemon, NCM support, axp20x-usb power status, a player account and BusyBox with udhcpc. Run sh check first. It reads prerequisites and cannot prove that NCM will bind or that a phone will accept the adapter.

The root-owned directory /opt/ga36-usb contains executable check, live, phone-dhcp and busybox. Start live only after initializing the MTP gadget, with the original USB manager stopped and a recovery path available. The optional boot argument assumes an initialized unbound gadget. Install ga36-mode under /usr/local/bin and use the lines from profile.ini.example in the platform section only on supported installations. Restore the original profile and firmware startup routine to roll back.

Automatic mode prepares NCM when USB power drops and the controller reports a detached cable. Allow about three seconds between hosts. On a configured connection without carrier it falls back to MTP after about seven seconds. This is a heuristic. A PC with an NCM driver may need PC files mode. Finish transfers before switching modes. Android Ethernet tethering still requires enabling sharing on the phone. The kernel supplies MAC addresses unless the integrator provides a device-local host-addr. The portable variant has not been tested with every phone. Optional phone-ssh is a local executable hook. No SSH service or credentials are installed by these scripts.

## Optional Moonlight controls

Moonlight Embedded is installed separately. Start a stream in gamepad mode and hold Fn (SDL Guide) for a local controls menu. Release Fn to dismiss it. The adapter reserves Guide for this menu.

| While holding Fn | Action |
| --- | --- |
| R1 | Toggle gamepad and mouse |
| D-pad up / down | Zoom in / out using Windows Magnifier |
| B | Close Magnifier |
| D-pad left / right | Request previous / next Sunshine display |
| X / Y | Toggle Windows keyboard / open Start |

Zoom affects the host desktop and can persist after disconnect. Win + Esc closes Magnifier locally. Sunshine receives Ctrl + Alt + Shift + F1 through F4 by default. Compile with -DDISPLAY_COUNT=2 for two monitors (supported range 1 to 9). The menu tracks the requested index starting at 1, without host feedback. Sunshine ordering may differ from Windows numbering.

In mouse mode the left stick moves the pointer, right stick scrolls vertically, A/B click left/right, X toggles the keyboard, Y opens Start and the D-pad sends arrow keys. Release sticks and buttons before switching. Without desktop.so the entry streams with standard controls. Keep overlay.h beside desktop.c when building.

Run the simulated SDL event test with cc test-desktop.c -o test-desktop and ./test-desktop.

Use a compatible Moonlight Embedded build with SDL2, tested with the GA36 build based on v2.7.1. The desktop input adapter expects that build's SDL2 event layout and exported input functions. It does not work with Moonlight Qt. Build desktop.so for the target with cc -shared -fPIC -O2 desktop.c -o desktop.so. Put the client, lib directory, adapter and executable stream.sh in /opt/ga36-moonlight and install moonlight.puppy like the scanner entry.

Set the local host file in ~/.config/kennel/moonlight/host to a Sunshine hostname or address. An optional phone-host file selects a different address during tethering. Run stream.sh pair as the player before streaming. Keep pairing keys private. On systems where HOME is visible over MTP, set MOONLIGHT_KEYDIR to a private, persistent player-owned directory outside the exported tree. Do not copy credentials between devices.
