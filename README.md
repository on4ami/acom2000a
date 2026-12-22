# Acom 2000A Control

Control Acom 2000A

Bedieningspaneel voor de ACOM 2000A eindversterker via een COM-poort, in de stijl van ACOM Director. Bedoeld voor Windows 11.

## Status

Getest met een nagebootste versterker, nog niet bevestigd met een echte 2000A. De inschakelpuls (DTR/RTS) en de tweede openingsmethode voor de COM-poort zijn nog niet op Windows getest.

## Functies

- LCD, vermogensbalken en meldlampen
- Antenne 0 tot 9, OPR/STB, ON/OFF en frequentiesegment op of neer
- Twee meetwaarden naar keuze uit 20
- Instelbare COM-poort, baudrate, pariteit, databits en stopbits
- Klein paneel, venster altijd bovenop, automatisch verbinden
- Communicatielog

Niet ingebouwd: auto-tune, bediening via het netwerk en de koppeling met Logger32 of DXLog.

## Gebruik

`index.html` is een Claude-artifact. De COM-poort is alleen bereikbaar als de pagina via de Claude-desktopapp voor Windows als app geinstalleerd is. In een gewone browser draait alleen een demonstratie.

De app schrijft een PowerShell-script (`bridge.ps1`) naar `%LOCALAPPDATA%\Acom2000AControl` en gebruikt dat om met de poort te praten.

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
