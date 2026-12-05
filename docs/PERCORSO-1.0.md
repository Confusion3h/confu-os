# Cosa manca per Confu OS 1.0

Confu OS non è ancora qualificato per sostituire il sistema principale.
Questa lista è l’ordine dei collaudi, non un elenco di funzionalità già
rilasciate.

| Fase | Criterio di accettazione |
|---|---|
| Installazione | Da ISO su VM BIOS e UEFI con disco vuoto: installazione, riavvio dal disco, login Xfce e profilo Confu al primo ingresso. Verificare che l’installazione si possa annullare prima di scrivere il disco. |
| Manutenzione | Applicare aggiornamenti Debian di sicurezza e una nuova versione del pacchetto Confu senza perdere applicazioni, configurazione o coda; ripristinare il profilo desktop e recuperare un’installazione interrotta. |
| Hardware | Prova su PC UEFI reale: Ethernet/Wi-Fi, audio, Bluetooth se presente, monitor, accelerazione grafica e sospensione. Separare firmware e driver facoltativi dal sistema base. |
| Android | Installazione su telefono reale, configurazione del MAC, almeno cinque cicli sospensione/risveglio nella LAN; conferma che la sessione e le app rimangano aperte. Nessuna promessa di riaccensione da rete mobile senza supporto del router. |
| Agenti AI | Provare con CLI reali, account dell’utente, progetto dedicato e approvazioni esplicite; rifiuto, timeout, riavvio e revoca delle credenziali devono funzionare. Niente shell remota o permessi amministrativi all’agente. |
| Distribuzione | Pacchetti e immagine pubblicati con checksum e firme della release, documentazione per backup e aggiornamento, test ripetibili prima di ogni pubblicazione. |

## Direzione del prodotto

- Il percorso RC2 usa Debian Live Xfce e Calamares: la sessione live permette
  di provare il desktop prima di installarlo. Il mirror Debian non è
  necessario per leggere i pacchetti già presenti sul supporto.
- Debian rimane a monte per kernel, driver, APT e aggiornamenti. I componenti
  Confu restano pacchetti separati, così si possono aggiornare o rimuovere.
- Dopo il collaudo installazione, il miglioramento più utile è una configurazione
  guidata del telefono e degli agenti, con diagnosi prima di chiedere permessi.
