# Confu OS RC4: installazione senza mirror

RC1 scaricava i componenti dell'installer e il desktop durante l'installazione.
Il nuovo percorso usa la Live Xfce ufficiale Debian 13.8 per PC Intel/AMD a 64
bit. La base e le dipendenze Confu sono disponibili localmente.

## Se hai la ISO Confu OS Live RC4

1. Crea una VM senza rete con disco nuovo da almeno 24 GB, 4 GB di RAM e
   firmware UEFI. Collega l'ISO, senza passare dischi reali alla VM.
2. Avvia la voce **Live system**. Puoi provare il desktop senza installare nulla.
3. Dal desktop apri **Install Debian** (Calamares). È l'installer Debian
   incluso, non un download. Non scegliere il percorso alternativo Debian
   Installer del menu di avvio per il collaudo di Confu.
4. Controlla il riepilogo: cancella solo il disco vuoto della VM se hai scelto
   «cancella il disco». Scegli un utente e una password tuoi.
5. A installazione finita, spegni la VM, rimuovi l'ISO e avvia dal disco. Dopo
   l'accesso a Xfce verifica che ci siano sfondo, barra Confu e app nel menu.
   `dpkg-query -W confu-os` e `confu inspect` aiutano a controllare.

## Percorso alternativo con due file: ISO ufficiale e kit Confu

Scarica [Debian Live Xfce](https://www.debian.org/CD/live/index.it.html) prima di
togliere la connessione. Conserva anche il kit in un disco o in una chiavetta
separati. Installa Debian dalla Live come sopra, seguendo Calamares. Una volta
avviato il sistema dal disco, estrai il kit e apri il terminale in quella cartella:

    sudo ./install-offline-on-debian-xfce.sh pacchetti
    confu-apply-theme
    confu-apply-layout

L'ultimo comando attiva la barra solo dopo la conferma e salva il profilo
precedente. Il kit non formatta né modifica il partizionamento. È destinato
alla base Live Debian 13.8 Xfce amd64; differenze nelle versioni dei pacchetti
potrebbero richiedere un kit aggiornato.

Dopo il collaudo riattiva la rete e installa gli aggiornamenti di Debian.
La Live e il kit non contengono credenziali, modelli AI o account collegati.
Il Wake-on-LAN e le integrazioni AI seguono le istruzioni nel README e
vanno verificate separatamente su hardware e account reali.

## Ricostruzione dell'ISO

`installer/prepare-live-root.sh` installa i pacchetti del kit in una copia
scrivibile della squashfs della Live ufficiale, senza rete. Avvialo come root
in una **VM di build dedicata** (non su un sistema principale) con
`LOWER OUTPUT PAYLOAD`: LOWER è il filesystem ufficiale montato come squashfs
in sola lettura; OUTPUT è un filesystem locale separato per l'overlay e il
risultato; PAYLOAD è la cartella dei pacchetti verificati. Servono mksquashfs,
dpkg e almeno 7 GB liberi su OUTPUT. Poi, sulla macchina di build:

    ./installer/build-offline-iso.sh debian-live-13.8.0-amd64-xfce.iso OUTPUT Confu-OS-0.3-RC4-Live-amd64.iso

Lo script controlla l'hash SHA512 della base e aggiorna le somme di integrità
interne. Firmeremo la release stabile separatamente dopo la qualificazione.
