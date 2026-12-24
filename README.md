# Acom 2000A Control

Control Acom 2000A

Bedieningspaneel voor de ACOM 2000A eindversterker via een COM-poort, in de stijl van ACOM Director. Bedoeld voor Windows 11.

## Installeren

Download `Acom2000AControl-Setup.exe` bij [Releases](https://github.com/on4ami/acom2000a/releases). Werkt op Windows 11 (64-bit), zonder beheerdersrechten. Het programma is niet digitaal ondertekend, dus Windows kan een SmartScreen-waarschuwing tonen.

## Status

De Claude-versie van het paneel werkt met een echte 2000A. De seriele code in het zelfstandige programma is nieuw en nog niet met een versterker getest. De inschakelpuls (DTR/RTS) is nog niet bevestigd.

## Functies

- LCD, vermogensbalken en meldlampen
- Antenne 0 tot 9, OPR/STB, ON/OFF en frequentiesegment op of neer
- Twee meetwaarden naar keuze uit 20
- Instelbare COM-poort, baudrate, pariteit, databits en stopbits
- Klein paneel, venster altijd bovenop, automatisch verbinden
- Onthoudt de positie en grootte van het venster
- Communicatielog

Niet ingebouwd: auto-tune, bediening via het netwerk en de koppeling met Logger32 of DXLog.

## Opbouw

- `index.html`: het paneel en het protocol. Werkt ook als Claude-artifact, dan via een PowerShell-script. In een gewone browser draait alleen een demonstratie.
- `main.go`, `serial_windows.go`, `shim.js`: het Windows-programma (WebView2-venster en COM-poort).
- `.github/workflows/release.yml`: bouwt, test en publiceert bij een tag `v*`.

Instellingen staan in `%APPDATA%\Acom2000AControl\settings.json`.

Seriele instellingen van de 2000A: 1200 baud, 8 databits, geen pariteit, 1 stopbit.

## Kabel

Zonder Remote Power-On adapter (RPON): enkel 2 naar 3, 3 naar 2 en 5 naar 5.

**Verbind pin 1 en 9 nooit.** Daar staat 48 V op voor de RCU, wat de COM-poort kan beschadigen.

Inschakelen vanaf de pc werkt alleen met de RPON-adapter.

## Bronnen

- Protocoldocument en code van AA6KJ: https://github.com/jmeloranta/acom2000
- Go-bibliotheek van DH1TW: https://github.com/dh1tw/acom2000
- ACOM Director Classic van M0YOM: https://www.m0yom.co.uk/acom-director/

Dit project heeft geen band met ACOM.
