# Acom 2000A Control

Control Acom 2000A

Bedieningspaneel voor de ACOM 2000A eindversterker via een COM-poort, in de stijl van ACOM Director. Bedoeld voor Windows 11.

**[Lees de handleiding](docs/HANDLEIDING.md)**

![Het paneel](docs/paneel.png)

## Installeren

Download `Acom2000AControl-Setup.exe` bij [Releases](https://github.com/on4ami/acom2000a/releases). Werkt op Windows 11 (64-bit), zonder beheerdersrechten. Het programma is niet digitaal ondertekend, dus Windows kan een SmartScreen-waarschuwing tonen.

## Status

De Claude-versie van het paneel werkt met een echte 2000A. De seriele code in het zelfstandige programma is nieuw en nog niet met een versterker getest. De inschakelpuls (DTR/RTS) is nog niet bevestigd.

## Functies

- LCD, vermogensbalken en meldlampen
- Antenne 0 tot 9, OPR/STB en ON/OFF
- Frequentiesegment kiezen met een bandknop, een frequentie of op en neer
- Segment vooraf laten kiezen volgens de TX-VFO van de radio, via MQTT
- Twee meetwaarden naar keuze uit 20
- Instelbare COM-poort, baudrate, pariteit, databits en stopbits
- Klein paneel, venster altijd bovenop, automatisch verbinden
- Onthoudt de positie en grootte van het venster
- Communicatielog
- Stuurt na het inschakelen 150 seconden geen commando's, zoals ACOM vraagt
- MQTT-bericht bij de ON/OFF-knop, met automatische detectie in Home Assistant

Niet ingebouwd: auto-tune, bediening via het netwerk en de koppeling met Logger32 of DXLog.

## Opbouw

- `index.html`: het paneel en het protocol. Werkt ook als Claude-artifact, dan via een PowerShell-script. In een gewone browser draait alleen een demonstratie.
- `main.go`, `serial_windows.go`, `shim.js`: het Windows-programma (WebView2-venster en COM-poort).
- `.github/workflows/release.yml`: bouwt, test en publiceert bij een tag `v*`.

Instellingen staan in `%APPDATA%\Acom2000AControl\settings.json`.

Seriele instellingen van de 2000A: 1200 baud, 8 databits, geen pariteit, 1 stopbit.

## MQTT en Home Assistant

Vul bij **MQTT en Home Assistant** de broker in en druk op **Bewaar en test**. Home Assistant toont dan vanzelf het apparaat **ACOM 2000A** met de gebeurtenis-entiteit **Aan-uitknop** (MQTT-integratie met automatische detectie).

Bij elke uitgevoerde druk op ON/OFF komt op topic `Acomremote`:

```json
{"event_type":"turn_on"}
```

of `turn_off`. Het bericht gaat met QoS 1 en zonder retain, zodat een herstart van Home Assistant de knop niet opnieuw indrukt.

Telemetrie komt als JSON (retained) op `Acomremote/telemetry` en verschijnt als sensoren bij hetzelfde apparaat: toestand, antenne, frequentiesegment, piekvermogen, temperatuur, storingen en de meetwaarden van de versterker. `Acomremote/status` is `online` of `offline`. De versterker meet twee waarden tegelijk, dus voor alle 20 vraagt het programma ze om de beurt op (ongeveer 30 seconden per ronde).

Trigger voor een automatisering:

```yaml
triggers:
  - trigger: mqtt
    topic: Acomremote
    payload: turn_on
    value_template: "{{ value_json.event_type }}"
```

De ON/OFF-functie van de versterker is een wisselfunctie. Laat Home Assistant dus geen inschakelpuls geven bij `turn_off`, en gebruik niet tegelijk de RPON-adapter en een relais.

Het wachtwoord wordt versleuteld bewaard (Windows DPAPI). Deze functie zit alleen in het Windows-programma, niet in het Claude-artifact.

## Kabel

Zonder Remote Power-On adapter (RPON): enkel 2 naar 3, 3 naar 2 en 5 naar 5.

**Verbind pin 1 en 9 van de RS-232-connector nooit.** Daar staat een voedingsspanning op, volgens ACOM's schema ongeveer +18 en -18 V. Dat kan de COM-poort beschadigen.

Inschakelen vanaf de pc werkt met de RPON-adapter of met een relais via MQTT, zie de [handleiding](docs/HANDLEIDING.md#7-inschakelen-vanaf-de-pc).

## Bronnen

- Protocoldocument en code van AA6KJ: https://github.com/jmeloranta/acom2000
- Go-bibliotheek van DH1TW: https://github.com/dh1tw/acom2000
- ACOM Director Classic van M0YOM: https://www.m0yom.co.uk/acom-director/

Dit project heeft geen band met ACOM.
