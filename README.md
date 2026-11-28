# wire-pod

`wire-pod` is fully-featured server software for the Anki (now Digital Dream Labs) [Vector](https://web.archive.org/web/20190417120536if_/https://www.anki.com/en-us/vector) robot. It was created thanks to Digital Dream Labs' [open-sourced code](https://github.com/digital-dream-labs/chipper).

It allows voice commands to work with any Vector 1.0 or 2.0 for no fee, including regular production robots.

## Fork Features & Improvements

This fork (`paulajane5/wire-pod`) includes enhancements for multi-robot environments, robotics UI, and embedded stability:

1. **Multi-Bot INI Coexistence (`token.go`):**
   - Fixed a loop variable bug in `ChangeGUIDInIni` where iterating over authenticated robots clobbered INI entries in multi-robot setups. Multiple Vector 2.0 robots now coexist seamlessly without credential collisions.
2. **On-Demand Safe Battery Telemetry (`botstatus.js` & `server.go`):**
   - Added an on-demand **Check Battery** action to the dashboard bot menu and robot settings page.
   - Designed to avoid battery drain: does not use continuous background polling loops, preserving Vector's 802.11 DTIM Wi-Fi power-save sleep cycles and avoiding locked gRPC sessions.
   - Displays live voltage, nominal/low state, and charger platform status with color-coded badges.
3. **Say Text with Automated Behavior Control (`bcassume.go` & `server.go`):**
   - Vector's internal `vic-engine` strictly requires active Behavior Control before executing `SayText` requests.
   - Refactored `/api-sdk/say_text` to automatically negotiate `OVERRIDE_BEHAVIORS` behavior control, deliver speech in Vector's native robotic voice, and immediately release control back to autonomous exploration.
   - Accessible directly from the dashboard 3-dot menu and robot configuration Quick Actions.
4. **Whisper.CPP Concurrency Mutex (`WhisperCpp.go`):**
   - Added thread synchronization around `Whisper_full` to prevent race conditions during rapid or overlapping voice prompts.

## Installation

The installation guide exists on the wiki: [Installation guide](https://github.com/kercre123/wire-pod/wiki/Installation)

## Wiki

Check out the [wiki](https://github.com/kercre123/wire-pod/wiki) for more information on what wire-pod is, a guide on how to install wire-pod, troubleshooting, how to develop for it, and for some generally helpful tips.

## Donate

If you want to :P

[![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://buymeacoffee.com/kercre123)

## PR guidelines

- Test it with a robot yourself first, if you can.
- Don't fill the code with tests and comments. Try to be relatively minimally invasive.
- No big overhauls of anything, please. Feel free to make your own fork if you want a new UI or something!
- PR descriptions should be concise. Briefly describe the old behavior, briefly describe the new behavior.

## Credits

- [Digital Dream Labs](https://github.com/digital-dream-labs) for open sourcing chipper and creating escape pod (which made this possible)
- [bliteknight](https://github.com/bliteknight) for making wire-pod more accessible with his easy-to-use pre-setup Linux boxes
- [dietb](https://github.com/dietb) for rewriting chipper and giving tips
- [fforchino](https://github.com/fforchino) for adding many features such as localization and multilanguage, and for helping out
- [xanathon](https://github.com/xanathon) for the publicity and web interface help
- Anyone who has opened an issue and/or created a pull request for wire-pod
