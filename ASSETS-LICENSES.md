# Third party assets

## Inter

`assets/`, `internal/uiwin/fonts/` and `internal/preview/fonts/` hold Inter
Regular, Medium and SemiBold, version 4.1, from https://rsms.me/inter/.

Copyright (c) 2016 The Inter Project Authors.
Licensed under the SIL Open Font License, Version 1.1.
The full licence text is in `assets/INTER-LICENSE.txt`.

The face is embedded in the exe and registered with GDI at start up. If that
registration ever fails, Windows substitutes a system face and the interface
still works.

## Everything else

No other third party code. The program uses the Go standard library only, plus
Win32 and GDI calls made through the standard library.
