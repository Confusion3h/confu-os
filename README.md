# Confu OS 0.3.0~rc4 · candidata al rilascio

Debian 13 + Xfce, un servizio Confu scritto in Go, un'app Android per inviare
Wake-on-LAN direttamente sul Wi-Fi di casa e una console mobile per inviare
lavori a Codex o Cursor. L'interfaccia riprende la galleria di
[Confu Client](https://confu-client.vercel.app/#gallery): in particolare il menu mostrato negli screenshot:
elementi bianchi, pulsanti arrotondati e sfondo sfumato blu-rosa, come nel menu del client (non nella home del sito). Non è ancora una distribuzione pronta per
uso quotidiano. Provala su una VM o su un PC secondario.

## 1 · Installa sul PC

Su Debian 13 amd64, usa il pacchetto fornito:

```sh
sudo apt install ./confu-os_0.3.0~rc4_amd64.deb
confu inspect
```

### Desktop normale, in stile Confu
Il layout è quello di un desktop moderno: barra in basso con Start, File,
Browser, Terminale e Console AI, elenco delle finestre aperte e area di sistema.
I programmi sono le app realmente installate in Linux. La schermata **Home**
resta facoltativa, non sostituisce il desktop.

- Su un sistema Xfce esistente installa anche `xfce4-panel-profiles`.
  Usa **Confu OS · Applica tema chiaro** per colori e sfondo; poi
  **Confu OS · Attiva barra desktop** (o `confu-apply-layout`). Il comando
  ti chiede conferma e salva il profilo precedente prima di sostituirlo.
  Per ripristinarlo usa `xfce4-panel-profiles load /percorso/del/backup.tar.bz2`
  con il percorso stampato dal comando.
- **Start** legge l’elenco delle app installate e supporta la ricerca, Invio
  ed Esc. Il suo contenuto entra con una breve scorrevole; anche il passaggio
  sulle righe ha una transizione. Se le animazioni GTK sono disattivate, non
  viene applicato quel movimento. Non sono state aggiunte animazioni alle
  finestre gestite da Xfce.
- Apri `docs/Confu-OS-Desktop-demo.html` nel browser per vedere l’anteprima
  interattiva del layout. In questa demo le finestre sono simulate e rispettano
  l'impostazione di sistema «Riduci movimento». Non occorre una connessione.

Per compilare dai sorgenti con Go 1.23 o successivo:
`go test ./...` e poi `./packaging/build-deb.sh`.
L'app Android ha istruzioni separate in `android/`.

## 2 · Sospendi e sveglia dal Wi-Fi di casa (senza Raspberry)

Il telefono deve stare sul Wi-Fi di casa; per il PC è raccomandato il cavo
Ethernet. Non usare il Wi-Fi ospiti, che spesso isola i dispositivi.
Linux e le app devono fermarsi temporaneamente, non terminare: la sospensione
conserva la sessione nella RAM. La scheda di rete e la memoria restano alimentate.
Se il PC offre **deep** (S3) usa quella modalità, purché risvegliabile; con altri
hardware può funzionare anche **s2idle**. Nessun programma riceve richieste
durante la sospensione: è la scheda Ethernet a rilevare il pacchetto di risveglio.

1. Nel firmware UEFI, abilita Wake-on-LAN / PME / Power On by PCI-E se
   disponibile. Non staccare l'alimentazione.
2. Usa `nmcli device status` per trovare il nome reale della porta Ethernet.
   `ip link show NOME_PORTA` mostra il suo indirizzo `link/ether`.
   `sudo ethtool NOME_PORTA` deve mostrare `g` fra le modalità supportate
   e `Wake-on: g` quando la ricezione del magic packet è attiva. Per un profilo
   gestito da NetworkManager, imposta esplicitamente:
   `sudo nmcli connection modify "NOME PROFILO" 802-3-ethernet.wake-on-lan magic`.
   Riattiva il profilo localmente quando puoi interrompere la connessione e verifica
   di nuovo. `cat /sys/power/mem_sleep` mostra tra parentesi la variante attiva.
3. Installa l'APK di anteprima e inserisci il MAC Ethernet. Inizia con
   `255.255.255.255` come broadcast; se la rete lo filtra, prova il broadcast
   esatto indicato da `ip -4 addr show NOME_PORTA` dopo `brd`.
4. Apri un'app di prova, lancia `confu sleep` o usa **Sospendi per il risveglio**
   nel menu. Aspetta che il PC sospenda e premi **Risveglia PC** sul telefono.
   Controlla che l'app già aperta ci sia ancora. Ripetilo dopo 5–10 minuti.
   Risveglio via Wi-Fi del PC, ibernazione e risveglio da arresto completo
   dipendono dall'hardware e non sono richiesti da questo percorso.

**Fuori casa:** la rete mobile non può inviare questo broadcast nella LAN.
Senza un router con funzione Wake-on-LAN o un dispositivo acceso nella LAN,
non si può svegliare un PC davvero sospeso da fuori. Se questa funzione serve
senza altro hardware, lascia attivo il PC e spegni solo lo schermo: la console
privata rimane raggiungibile, ma il consumo è più alto.

Riferimenti: [stati di sospensione Linux](https://docs.kernel.org/admin-guide/pm/sleep-states.html)
e [opzioni Wake-on-LAN di NetworkManager](https://www.networkmanager.dev/docs/api/1.48.10/nm-settings-nmcli.html).

## 3 · Apri la console AI dal telefono quando il PC è sveglio

Il servizio gira **sullo stesso PC**, senza relay per il risveglio. Crea due
token distinti: uno da incollare nella console mobile e uno riservato al PC.
Copia il token del telefono in un gestore password, non in URL o screenshot.

```sh
umask 077
mkdir -p ~/.config/confu
test ! -e ~/.config/confu/hub.env && test ! -e ~/.config/confu/pc.env && (
  set -eC
  PHONE=$(confu token)
  PC=$(confu token)
  printf 'CONFU_PHONE_TOKEN=%s\nCONFU_PC_TOKEN=%s\n' "$PHONE" "$PC" > ~/.config/confu/hub.env
  printf 'CONFU_HUB=http://127.0.0.1:8080\nCONFU_PC_TOKEN=%s\n' "$PC" > ~/.config/confu/pc.env
  printf 'Token telefono: %s\n' "$PHONE"
)
systemctl --user daemon-reload
systemctl --user enable --now confu-hub.service confu-worker.service
```

Usa `http://127.0.0.1:8080` solo per la prova dal PC. Per il telefono
usa HTTPS privato. Ad esempio, con [Tailscale Serve](https://tailscale.com/docs/reference/examples/serve)
già installato e collegato su entrambi i dispositivi, usa sul PC
`tailscale serve --bg 8080`. Copia l'URL HTTPS che il comando restituisce nella
console Android. Non usare Funnel o port forwarding. Anche una tua LAN HTTPS
va bene: per l'ascolto fuori da loopback configura `CONFU_BIND`,
`CONFU_TLS_CERT` e `CONFU_TLS_KEY` con un certificato attendibile dal telefono.
Non esporre pubblicamente la porta. Se vuoi i servizi utente attivi al boot anche
prima dell'accesso, abilita il lingering per il tuo utente con
`loginctl enable-linger "$USER"` (l'amministratore può doverlo autorizzare).
Al risveglio da sospensione i servizi già aperti riprendono da soli.

## 4 · Collega Codex o Cursor

1. Installa e autentica sul PC la CLI di [Codex](https://learn.chatgpt.com/docs/developer-commands?surface=cli)
   oppure `cursor-agent` ([Cursor Agent CLI](https://prod.cursor.com/blog/cli)).
2. Nel tuo progetto Git fidato copia la cartella
   `/usr/share/confu/skills/confu-operator` in `.agents/skills/` per Codex o
   in `.cursor/skills/` per Cursor. Evita cartelle condivise con segreti.
3. Dal telefono scrivi per esempio «Spiegami dove sono i test del parser».
   La console mette la richiesta in coda. Dal terminale del PC:
   ```sh
   set -a; . ~/.config/confu/pc.env; set +a
   cd /percorso/del/progetto
   confu review
   confu review -id ID_REALE
   ```
4. Rileggi testo, cartella e agente prima di digitare **ESEGUI**. Codex parte in
   sola lettura. Per scrivere nel progetto, scegli intenzionalmente
   `confu review -mode workspace-write -id ID_REALE`. L'adattatore Cursor
   apre la CLI interattiva sul PC; mantieni attive le approvazioni di Cursor.
   Codex può rimandare una risposta al telefono solo se leggi l'anteprima e
   digiti **CONDIVIDI**; Cursor riporta solo lo stato di fine sessione.

Questa anteprima **non esegue prompt incustoditi**, non sblocca il PC da
remoto, non installa i provider o i modelli, non cattura lo schermo e non dà
all'AI accesso ad altre app, alla shell da remoto o a tutto il sistema.
I servizi lavorano con i permessi utente. Le richieste restano nell'archivio
locale privato dell'hub (`~/.config/confu/data/jobs.json`, max 24); dopo un
riavvio una richiesta interrotta è marcata fallita e non riparte da sola.
Non inserire segreti nei prompt. Il Magic Packet non è una password né sblocca
la sessione: al ritorno resta in vigore il blocco schermo di Linux.

## Installazione offline e ricostruzione dell'ISO

Il supporto Live usa Debian 13 Xfce e Calamares, con i pacchetti già presenti
sul supporto. Per il primo test non serve un disco reale: crea una VM UEFI,
con almeno 4 GB di RAM e un disco vuoto da almeno 24 GB. Dal menu scegli
**Live system**, poi dal desktop **Install Debian**. Al termine scollega
l'ISO e riparti dal disco virtuale. Vedi [la guida offline](docs/OFFLINE.md).
Non installare ancora su un PC principale o su dischi contenenti dati.
