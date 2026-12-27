Bedieningspaneel voor de ACOM 2000A, als zelfstandig Windows-programma (Windows 11, 64-bit).

- **Acom2000AControl-Setup.exe**: installer met snelkoppeling in het startmenu, zonder beheerdersrechten.
- **Acom2000AControl.exe**: hetzelfde programma zonder installatie.

De bestanden zijn niet digitaal ondertekend. Windows kan daarom een SmartScreen-waarschuwing tonen.

Nieuw in beta.7:
- Antennes die je niet gebruikt van het paneel halen, bij Instellingen.
- Buistemperatuur toont geen -272 °C meer zolang de versterker nog geen waarde geeft.

Nieuw in beta.6:
- Het segment vooraf kiezen volgens de TX-VFO van de radio, met de frequentie die een OmniRig-brug via MQTT stuurt. Aan te zetten bij MQTT en Home Assistant.

Nieuw in beta.5:
- Het paneel toont het frequentiebereik in plaats van alleen het segmentnummer. Home Assistant krijgt het ook.
- Snellere uitlezing: metric A en B krijgen altijd voorrang op de andere meetwaarden. Tijdens het zenden krijgt MQTT elke seconde een bericht.
- Bandknoppen van 160 tot 10 m. Elke knop gaat naar het laatst gebruikte segment van die band.
- Een segment kiezen door een frequentie in te typen, bijvoorbeeld `14050` of `14.050`.

Nieuw in beta.4:
- Oplossing voor `MICROPROCESSOR CONFLICT` bij het opstarten: het programma stuurt niets meer naar een versterker die uit staat, opstart of opwarmt. Na het openen van de poort luistert het eerst 10 seconden.
- Inschakelen vraagt nog maar een druk op ON/OFF. Uitschakelen blijft twee keer.
- De versie staat onder Versterkergegevens.
- Gebruikershandleiding: https://github.com/on4ami/acom2000a/blob/main/docs/HANDLEIDING.md

Nieuw in beta.3:
- MQTT-bericht op topic `Acomremote` bij de ON/OFF-knop. Home Assistant vindt de knop vanzelf.
- Telemetrie via MQTT: toestand, antenne, vermogen, temperatuur, storingen en tot 20 meetwaarden als sensoren in Home Assistant.
- Na het inschakelen stuurt het programma 150 seconden geen commando's, zoals ACOM vraagt.
- Foute vermelding van 48 V op de RS-232-connector verbeterd.

Nieuw in beta.2: het programma onthoudt de positie van het venster, en de grootte van het grote en het kleine paneel apart.

Testversie: het paneel is in gebruik met een echte 2000A, maar de seriele code in dit zelfstandige programma is nieuw en nog niet met een versterker getest. Begin in STANDBY, zonder stuurvermogen.

**Verbind pin 1 en 9 van de RS232-kabel nooit.** Daar staat een voedingsspanning op, volgens ACOM's schema ongeveer +18 en -18 V.
