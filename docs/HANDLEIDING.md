# Handleiding Acom 2000A Control

Met dit programma bedien je een ACOM 2000A vanaf een Windows 11-pc via de RS-232-poort van de versterker.

[Installeren](#1-installeren) · [Kabel](#2-kabel) · [Verbinden](#3-verbinden) · [Het paneel](#4-het-paneel) · [Bedienen](#5-bedienen) · [Metingen](#6-metingen) · [Inschakelen vanaf de pc](#7-inschakelen-vanaf-de-pc) · [MQTT en Home Assistant](#8-mqtt-en-home-assistant) · [Problemen](#9-problemen-oplossen)

> **Testversie.** De seriële code van het Windows-programma is getest met een nagebootste versterker, maar nog niet bevestigd met een echte 2000A. Begin in STANDBY, zonder stuurvermogen, en vergelijk de waarden met de RCU.

## 1. Installeren

1. Download `Acom2000AControl-Setup.exe` bij [Releases](https://github.com/on4ami/acom2000a/releases), onder **Assets**.
2. Start het bestand. Beheerdersrechten zijn niet nodig.
3. Open **Acom 2000A Control** via het startmenu.

Het programma is niet digitaal ondertekend. Toont Windows een SmartScreen-waarschuwing, kies dan **Meer info** en **Toch uitvoeren**.

**Bijwerken:** sluit het programma en start de nieuwe installer. Je instellingen blijven behouden.

## 2. Kabel

Gebruik een RS-232-poort of een USB-naar-RS-232-adapter en een kabel met deze verbindingen:

| Pc (DB9) | Versterker, RS-232 (DB9) |
|---|---|
| 2 | 3 |
| 3 | 2 |
| 5 | 5 |

> **Verbind pin 1 en 9 van de RS-232-connector nooit.** Daar staat een voedingsspanning op, volgens ACOM's schema ongeveer +18 en −18 V. Die kan je COM-poort beschadigen.

Trek de netstekker van de versterker uit voor je iets aan de connectoren verandert.

## 3. Verbinden

1. Sluit andere programma's die dezelfde COM-poort gebruiken, zoals ACOM Director. Een poort kan maar door één programma tegelijk gebruikt worden.
2. Kies onder **Instellingen** je COM-poort. Poorten die Windows kent, hebben de vermelding **(gevonden)**.
3. Druk op **OPEN**.

![Instellingen](instellingen.png)

Laat de poort op **1200 baud, geen pariteit, 8 databits en 1 stopbit** staan. Dat zijn de vaste instellingen van de 2000A. Na een wijziging druk je op **CLOSE** en daarna op **OPEN**.

| Instelling | Betekenis |
|---|---|
| Automatisch verbinden bij het starten | Opent de poort meteen als het programma start |
| Venster altijd bovenop | Houdt het paneel zichtbaar boven andere vensters |
| Remote Power-On adapter (RPON) | Alleen aanvinken als je die adapter hebt, zie [hoofdstuk 7](#7-inschakelen-vanaf-de-pc) |
| Duur van de inschakelpuls | Alleen van belang met de RPON-adapter |

## 4. Het paneel

![Het paneel tijdens het zenden](paneel.png)

**Display**

| Regel | Inhoud |
|---|---|
| 1 | Temperatuur van de uitlaatlucht, elk blokje is 10 °C, en de toestand: `OPER`, `STBY`, `COOL` of `OFF` |
| 2 | Frequentiesegment, antenne, en `USR` (eigen afstemming) of `DEF` (standaardafstemming) |
| 3 en 4 | De twee gekozen metingen, het aftellen tijdens het opwarmen, of een foutcode |

**Meldlampen**

| Lamp | Betekenis |
|---|---|
| PROT | Een beveiliging heeft ingegrepen |
| HEATER | Gloeidraden. Knippert tijdens het opwarmen |
| PLATE | Er loopt anodestroom |
| DRIVE | Er is stuurvermogen |
| OPR / STB | Operate of standby |
| POWER | Versterker aan. Knippert tijdens het nakoelen |

De balken tonen het uitgaande vermogen in kW en het gereflecteerde vermogen in W. Onder het display staan meldingen van het programma.

**Klein paneel** verbergt alles behalve het display, de balken, de lampen en de knoppen OPR/STB en ON/OFF. Het programma onthoudt de plaats van het venster en de grootte van elk paneel.

![Klein paneel](klein.png)

## 5. Bedienen

| Knop | Werking |
|---|---|
| **OPR/STB** | Wisselt tussen operate en standby |
| **ANT 0 – 9** | Kiest een antenne en laat de versterker daarvoor afstemmen. Ongebruikte antennes haal je weg bij **Instellingen**, onder **Antennes op het paneel** |
| **160 M** tot **10 M** | Gaat naar het laatst gebruikte segment van die band. De eerste keer is dat het begin van de band |
| **Frequentie** en **Kies segment** | Gaat naar het segment van die frequentie. `14050`, `14.050` en `14,05` zijn hetzelfde |
| **SEG − / +** | Gaat naar het vorige of volgende frequentiesegment |
| **ON/OFF** | Schakelt de versterker in of uit. Inschakelen: **één** druk. Uitschakelen: **twee** keer binnen 4 seconden |

**Beveiligingen**
- Tijdens het zenden kun je niet van antenne of segment wisselen en niet naar operate gaan.
- Is er stuurvermogen en wil je naar standby, dan vraagt het programma een tweede druk.
- Na het inschakelen stuurt het programma 150 seconden geen commando's, zoals ACOM vraagt. Alleen uitschakelen kan dan nog.

Antwoordt de versterker niet, dan staat er `GEEN ANTWOORD`. Dat is normaal als hij uit staat. Het programma stuurt dan niets en luistert alleen, zodat het de versterker niet stoort bij het opstarten. Zodra de versterker weer iets laat horen, wacht het 150 seconden voor het zelf iets stuurt.

Na **OPEN** luistert het programma eerst 10 seconden. Start het programma bij voorkeur vóór de versterker, of wacht tot die opgewarmd is.

Het display wijzigt pas als de versterker de opdracht bevestigt.

## 6. Metingen

Kies bij **Metric A** en **Metric B** wat je wilt zien en druk op **START**. De versterker meet twee waarden tegelijk.

| Groep | Metingen |
|---|---|
| Vermogen | Forward Power, Reflected Power, SWR, Drive Power, Power Gain, DC Input Power |
| Anode | High Voltage, Plate Current, Plate RF Voltage |
| Roosters | Bias Voltage, Control Grid Current, Screen Current, Screen Voltage |
| Gloeidraden | Filament Voltage, IF Front Tube, IF Rear Tube |
| Overige | Frequency, Mains Voltage, Temp Front Tube, Temp Rear Tube |

Staat de RCU zelf in het menu MEASURE, dan kan de pc niet meten. Verlaat dat menu op de RCU.

## 7. Inschakelen vanaf de pc

Uitschakelen kan altijd. **Inschakelen** kan alleen als iets **pin 5 van de RCU-connector** kort met massa verbindt. Laat de hoofdschakelaar van de versterker daarvoor aan staan. Kies **één** van deze manieren.

### Met ACOM's RPON-adapter

De adapter schakelt als DTR en RTS van de COM-poort allebei aan zijn.

1. Gebruik een volledige nulmodemkabel: 2-3, 3-2, 4-6, 6-4, 7-8, 8-7 en 5-5. Pin 1 en 9 blijven los.
2. Vink **RPON** aan bij Instellingen en begin met een puls van 3 seconden.
3. Druk op **ON/OFF**. Het duurt ongeveer 20 seconden voor de versterker zich bij het programma meldt.

Goedkope USB-adapters sturen DTR en RTS niet altijd, of met een te lage spanning. Meet dit na. Aansluitgegevens staan in de [handleiding van ACOM](https://www.acom-bg.com/sites/default/files/manuals/ACOM%20RPON%20User%20Manual%20GB%2001_2011.pdf).

### Met een netwerkrelais

Een relais met **potentiaalvrij contact** sluit pin 5 en pin 9 van de RCU-connector 1 seconde kort. Home Assistant stuurt het relais aan, zie [hoofdstuk 8](#8-mqtt-en-home-assistant).

1. Trek de netstekker uit en controleer met een meter dat pin 9 van de **RCU-connector** massa is.
2. Maak een DB9-tussenstuk met alle pinnen rechtdoor, zodat de RCU blijft werken, en tak pin 5 en 9 af.
3. Sluit ze aan op **COM en NO** van het relais. Gebruik nooit NC en zet nooit spanning op pin 5.
4. Laat **RPON uit** in het programma.

> Schakel maar op **één** plaats in: het programma, Home Assistant **of** de RCU. Wacht daarna minstens 60 seconden voor je het opnieuw probeert.
>
> De inschakelfunctie is een wisselfunctie: een puls terwijl de versterker aan staat, kan hem uitschakelen. Zorg dat het relais vanzelf loslaat en gebruik nooit twee manieren tegelijk.

## 8. MQTT en Home Assistant

![MQTT-instellingen met voorbeeldwaarden](mqtt.png)

De waarden in deze afbeelding zijn voorbeelden. Vul je eigen gegevens in:

1. Open **MQTT en Home Assistant** onderaan in het programma.
2. Vul het adres van je MQTT-broker in, met je gebruiker en wachtwoord als de broker die vraagt.
3. Klik op **Bewaar en test**. Dat stuurt geen ON of OFF.

Het wachtwoord wordt versleuteld op je pc bewaard en is alleen leesbaar voor jouw Windows-gebruiker. Zonder TLS gaat het wel onversleuteld over je netwerk naar de broker.

In Home Assistant heb je de MQTT-integratie nodig, met automatische detectie aan. Dan verschijnt vanzelf het apparaat **ACOM 2000A** met de knop en de sensoren.

### Topics

| Topic | Inhoud |
|---|---|
| `Acomremote` | `{"event_type":"turn_on"}` of `{"event_type":"turn_off"}` bij elke uitgevoerde druk op ON/OFF |
| `Acomremote/telemetry` | Alle gegevens als JSON |
| `Acomremote/status` | `online` of `offline` |

`Acomremote` is de standaardnaam. Je kunt een ander topic kiezen.

### Telemetrie

De sensoren tonen toestand, antenne, frequentiesegment, piekvermogen, temperatuur, storingen en de metingen. Met **Alle 20 meetwaarden** vraagt het programma ze om de beurt op, in ongeveer 20 tot 25 seconden per ronde. Metric A en B krijgen altijd voorrang. Kies daar dus wat je het snelst wilt zien, bijvoorbeeld Forward Power en SWR. Tijdens het zenden gaat er elke seconde een MQTT-bericht uit, wat het ingestelde interval ook is.

| Toestand | Betekenis |
|---|---|
| `off` | Uit |
| `cooling` | Uitgeschakeld, koelt na |
| `switching_on` | Inschakelsignaal gegeven, wacht op antwoord |
| `warming_up` | Warmt op |
| `standby` / `operate` | Klaar / in gebruik |
| `on` | Aan, stand nog niet bekend |

### Segment volgens de radio

Publiceert een ander programma, zoals een OmniRig-brug, de frequentie van je radio via MQTT, dan kan het segment al klaarstaan voor je zendt.

1. Vul de broker in zoals hierboven.
2. Vink **Kies het segment vooraf volgens de TX-VFO van de radio** aan.
3. Vul het topic van de radio in, bijvoorbeeld `radio/mijnradio`.
4. Kies de TX-VFO: **Automatisch**, **Altijd VFO A** of **Altijd VFO B**.

| Topic | Inhoud |
|---|---|
| `radio/mijnradio/vfoa/frequency` | Frequentie van VFO A in Hz |
| `radio/mijnradio/vfob/frequency` | Frequentie van VFO B in Hz |
| `radio/mijnradio/tx_vfo` | `A` of `B`, nodig voor **Automatisch** bij split. Ontbreekt dit, dan geldt VFO A |
| `radio/mijnradio/status` | Bij `offline` wisselt het programma niet |

- Het programma wisselt pas als de frequentie 0,7 seconde stilstaat, en nooit tijdens het zenden of opwarmen.
- Kies je daarna zelf een ander segment, of doet de versterker dat, dan blijft dat staan tot de radio naar een ander segment gaat.

### Voorbeeld: inschakelen met een ESPHome-relais

Dit voorbeeld gebruikt een D1 mini met een relay shield op D1. Voeg het toe aan de ESPHome-configuratie van je eigen toestel:

```yaml
switch:
  - platform: gpio
    id: acom_relay
    pin: D1
    internal: true
    restore_mode: ALWAYS_OFF

script:
  - id: acom_pulse
    mode: single
    then:
      - switch.turn_on: acom_relay
      - delay: 1s
      - switch.turn_off: acom_relay
      - delay: 10s   # negeert een tweede druk

button:
  - platform: template
    name: "ACOM 2000A inschakelpuls"
    on_press:
      - script.execute: acom_pulse
```

Dit is voor een relais dat inschakelt bij een hoog signaal. Bij een module die op laag schakelt, voeg je `inverted: true` toe aan de pin. Test altijd eerst zonder de versterker: het contact moet in rust open zijn.

Automatisering in Home Assistant. Vervang de entiteit door die van jouw toestel:

```yaml
alias: ACOM 2000A inschakelen
triggers:
  - trigger: mqtt
    topic: Acomremote
    payload: turn_on
    value_template: "{{ value_json.event_type }}"
actions:
  - action: button.press
    target:
      entity_id: button.jouw_toestel_acom_2000a_inschakelpuls
```

Reageer alleen op `turn_on`. Uitschakelen doet het programma zelf via de COM-poort.

## 9. Problemen oplossen

| Melding of probleem | Oplossing |
|---|---|
| De poort is in gebruik door een ander programma | Sluit dat programma en druk opnieuw op **OPEN** |
| De poort bestaat niet op deze pc | Controleer de adapter en kies een poort met **(gevonden)** |
| De driver weigert de poort te openen | Trek de USB-adapter uit, wacht 10 seconden en steek hem terug in. Werkt dat niet, vernieuw dan de driver of probeer een andere adapter |
| De versterker antwoordt niet | Normaal als hij uit staat. Staat hij aan, controleer dan de kabel (2-3, 3-2, 5-5) en de gekozen poort |
| `MICROPROCESSOR CONFLICT` op de RCU | Zet de versterker 5 minuten uit en probeer opnieuw, zoals ACOM voorschrijft. Schakel daarna in zonder een tweede druk of puls. Gebruik beta.4 of nieuwer, want oudere versies stuurden berichten tijdens het opstarten. Controleer ook of de RS-232-kabel alleen 2-3, 3-2 en 5-5 verbindt als je geen RPON hebt |
| Geen bevestiging van de versterker ontvangen | Kijk op de RCU wat de versterker doet en probeer opnieuw |
| De versterker meldt een fout | Kijk op de RCU onder HELP voor de betekenis van de code |
| De versterker reageert niet op het inschakelen | Controleer de hoofdschakelaar en de adapter of het relais |
| De broker weigert de gebruikersnaam of het wachtwoord | Vul beide opnieuw in en klik op **Bewaar en test** |
| Sensoren in Home Assistant zijn onbeschikbaar | Start het programma. Zonder het programma is er geen telemetrie |

**Hulp vragen:** open **Communicatielog** en klik op **Kopieer log**. Kijk de tekst na voor je ze openbaar deelt: bij een verbindingsfout kan het adres van je broker erin staan, en ook het serienummer van je versterker.

**Instellingen wissen:** sluit het programma en verwijder de map `%APPDATA%\Acom2000AControl`.

## Niet ingebouwd

Auto-tune, bediening via het netwerk en een koppeling met Logger32 of DXLog.

Dit project heeft geen band met ACOM.
