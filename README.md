# Ferry

Ferry lets you open a folder or a website from your computer on any other device, just by using its browser. Phones, laptops, a friend's PC: nothing needs installing on their end. It works on the same Wi-Fi, and from anywhere if you switch that on. It's free and there's no account.

I built it because every time I wanted to move a few files between my own devices, or show someone a site I was working on, I ended up reaching for a paid service or a cable.

<p align="center"><img src="docs/app.png" width="720" alt="The Ferry window while sharing a folder: the folder's files on the left, and the PIN, link and QR code on the right"></p>

## Download

Grab the latest version from the [Releases page](../../releases/latest).

| Computer | File |
| --- | --- |
| Windows | `ferry-windows-x64.exe` (or `ferry-windows-arm64.exe` for ARM laptops, like Snapdragon ones) |
| Mac (Apple Silicon or Intel) | `ferry-mac.dmg` |

### Opening it the first time on Windows

Windows will say **"Windows protected your PC"**, because I don't pay for a code signing certificate. Click **More info**, then **Run anyway**.

When you start sharing, Windows asks if Ferry can use the network. Pick **Allow** (private networks), otherwise other devices can't reach it.

### Opening it the first time on Mac

1. Open `ferry-mac.dmg` and drag **Ferry** onto the **Applications** folder next to it. Then eject the Ferry disk in Finder.
2. Open it. macOS will say it can't check the app for malware. Click **Done**.
3. Go to **System Settings > Privacy & Security**, scroll down, and click **Open Anyway** next to Ferry. Enter your password.

You only have to do that once. If macOS asks whether Ferry can accept incoming connections, say **Allow**.

## Using it

1. Open Ferry. A short animation plays and then its window opens.
2. On the **Share** page, choose **A folder** or **A website**. When you pick a folder, the list shows exactly what visitors will see.
3. Click **Start sharing**.
4. On the other device, scan the QR code, or type in the link and the PIN.

While you share, the window lists who has opened it (like "iPhone (192.168.1.23)") and when they were last there, and the recent activity shows what they opened, downloaded or uploaded.

You can close the window and Ferry keeps running, with its icon in the tray at the bottom right on Windows (it may be tucked under the small arrow) or in the menu bar at the top on a Mac. The icon gets a green dot while something is shared. Click it for a menu with **Copy link**, **Stop sharing**, **Open Ferry** and **Quit Ferry**. On Windows a left click opens the window. On Linux there is no tray icon, so Ferry quits on its own when nothing is shared and the window has been closed for 3 minutes.

If you only need it for a while, pick a time under **Stop sharing by itself** (15 minutes, an hour, 4 hours or a day) before you start. The window counts down, and sharing stops at that time even if you've forgotten about it.

If sharing slows down the internet for others at home, pick a **Speed limit** (1, 5, 10 or 25 MB a second). It counts everyone together, uploads included.

To have Ferry ready whenever you use the computer, tick **Open Ferry when I sign in to this computer** in **Settings**. It then starts quietly in the tray without opening its window.

To share a folder straight from File Explorer or Finder, right-click it and choose **Share with Ferry**. Ferry opens on the Share page with that folder picked and asks before it starts. On Windows 11 it's under **Show more options**. On a Mac it's under **Quick Actions** or **Services**; if you don't see it, open Ferry once from Applications, or turn it on in System Settings > Keyboard > Keyboard Shortcuts > Services. You can remove it from the menu in **Settings**.

### Sharing a folder

Under **Visitors can**, choose what people get:

- **Open and download files.** They can browse it, open or download files and grab a whole folder as a zip.
- **Open, download and upload files.** The same, plus dragging files onto the page to upload them.
- **Only upload files.** A drop box: they get a page to send you files and can't see anything already in the folder. Handy for collecting photos from everyone after a party. Drop boxes don't show up on other computers' Receive page.

Pictures show a small thumbnail in the list, and other files show a tag with their type, like PDF or ZIP. A folder that is mostly photos opens as a grid of big thumbnails, and visitors can switch between **List** and **Grid**. On a phone the page has big buttons, a **Send files** button at the bottom of the screen, and it can be added to the home screen with Ferry's icon. Nothing gets overwritten: if someone uploads a second `photo.jpg` it's saved as `photo (1).jpg`.

### Sending a link or a note

While you share a folder, the **Text** box in the window shows a link, a Wi-Fi password or a note to everyone on the folder page, with a **Copy** button. If visitors can upload, they can send text back the same way, and it appears in the window. Everyone with the PIN can read the texts, and they're gone when sharing stops.

### Sharing a website

If you've got a site running on your computer, like a dev server on port 3000, Ferry passes visitors through to it so they see exactly what you see. Live reload still works.

### Access from anywhere

Tick **Also allow access from outside this Wi-Fi** and you get a second link that works on any network. It uses a free Cloudflare tunnel. The first time, Ferry downloads Cloudflare's official `cloudflared` program (about 40 MB) and keeps it for next time. The link changes every time you start sharing, and visitors still need the PIN.

### Keeping a folder up to date from another computer

On the **Receive** page, Ferry looks for other computers on your Wi-Fi that are sharing a folder. Click one, choose a folder on this computer and type the PIN from the other one, then click **Start receiving**. Ferry copies the folder and keeps checking for changes. Files removed on the other computer are moved to a `.ferry-removed` folder here rather than deleted, and files you add yourself are left alone. The Receive page lists everything moved aside under **Replaced and removed**, with a **Restore** button. If the other computer still has a file with the same name, yours comes back as `name (restored).ext`. Moved-aside files are cleared out after 30 days unless you tick **Keep replaced and removed files forever** in **Settings**. On the sharing computer, tick **Keep the same PIN when sharing starts again** so this keeps working after a restart.

### Transferring files with a server (FTP and SFTP)

Click **Transfer files** at the top of the window, then **Connect to a server**, like your website host, a NAS drive or a Raspberry Pi. It works like FileZilla: your computer's files on the left, the server's on the right.

- Pick the kind of server: **SFTP**, **FTP over TLS**, **FTPS** (implicit) or plain **FTP**. Your host's control panel usually says which one to use. For SFTP you can leave the password empty to log in with your SSH key.
- Select files and click **Upload to server** or **Download here**, or drag them from one side to the other. Whole folders work too.
- Transfers run in the strip along the bottom, two at a time (choose 1, 2 or 3 in **Settings > Transfer files**), with progress, and you can cancel any of them. You can keep browsing while they run. If a server only allows one connection, Ferry notices and does one at a time.
- If a transfer stops because the connection dropped, or you cancelled it, click **Resume** and it carries on from where it stopped instead of starting over. Unfinished transfers are still there after you restart Ferry: connect to the same server and click **Resume**. **Clear finished** gives up on them and tidies away the partly downloaded files.
- On both sides you can make folders, rename and delete. Deleting on your computer's side moves things to the Recycle Bin or Trash, so you can get them back. If that is not possible (on some USB drives), Ferry asks before deleting for good.
- In the file lists, the up and down arrow keys move between rows, Space selects, Enter opens a folder and Delete deletes.
- Your last 10 connections are listed under **Recent connections** when you connect, along with the folder you had open. Click one to fill in the details. Tick **Remember password** when you connect and Ferry keeps it in your computer's own password store (Credential Manager on Windows, Keychain on a Mac), never in its own files; next time, clicking the recent connection connects straight away. Removing a recent connection forgets its password too.

The first time you connect to a server, Ferry shows its fingerprint and asks if you trust it, the same way FileZilla does. If that fingerprint ever changes, Ferry refuses to connect and tells you, because it can mean someone is pretending to be the server. If the server really was reinstalled, remove it under **Settings > Trusted servers** and connect again. Servers already in your `~/.ssh/known_hosts` are trusted automatically.

### Notifications

When Ferry's window is closed or behind other windows, it tells you in a notification when someone sends you files or a text, when transfers that took a while are finished, and when an update is ready. Several at once are grouped into one. Click a notification to open Ferry. Each kind can be switched off in **Settings > Notifications**. On a Mac, macOS asks once whether Ferry may show notifications.

### Updates

Each time Ferry opens, it checks GitHub for a newer release. If there is one, it downloads it in the background and a banner across the top of the window says it's ready. Click **Restart to update** when it suits you. Ferry restarts on the new version, and your settings are kept. Sharing stops during the restart, so you'll need to start it again. If the check can't reach GitHub, Ferry just tries again next time. Before installing, Ferry checks the download against the checksum published with the release, and throws it away if it doesn't match.

## Keeping it safe

- Nobody gets in without the PIN or one of the QR codes. You get a new PIN every time you start sharing.
- 5 wrong PINs locks that device out for a minute. 30 wrong PINs from anyone pauses all logins for 10 minutes.
- Visitors can't see anything outside the folder you picked.
- The QR codes log people in without the PIN, so only show them to people you trust.
- The window shows every device that has opened the share. If you see one you don't recognise, stop sharing and start again to get a new PIN (untick **Keep the same PIN** first if it's on).
- The Ferry window only opens on your own computer. Other devices can't control it.
- On the same Wi-Fi the connection isn't encrypted, so someone else on that network could in theory see what's being sent. Stick to networks you trust. The anywhere link is encrypted (HTTPS).
- Updates are checked against the checksums published with each release before they are installed.
- On the Transfer files page, SFTP, FTP over TLS and FTPS are encrypted. Plain FTP sends everything, including your password, as readable text, so only use it on your own network.

## Where it keeps things

Ferry remembers your last choices (folder, port, checkboxes), your recent server connections (without passwords, which go in the system password store if you ask), unfinished transfers and the servers you chose to trust, in small files in your user config folder:

- Windows: `%AppData%\ferry`
- Mac: `~/Library/Application Support/ferry`

The downloaded `cloudflared` goes in your cache folder under `ferry`. Delete either folder to reset it.

The same settings folder holds `ferry.log`, a short log of what Ferry did (it stays under about 1 MB). If you report a problem, **Settings > Copy details** copies the useful part for you, with login codes and your user folder name left out.

## Terminal version

It's the same program, just run from a terminal. Download `ferry-cli-windows-x64.exe`, `ferry-cli-mac-arm64`, `ferry-cli-mac-intel` or `ferry-linux-x64` and run:

```
ferry files                  share the current folder
ferry files ~/Pictures       share a specific folder
ferry site 3000              share a website running on port 3000

  --internet        also give a link that works from anywhere
  --pin 123456      pick the PIN yourself
  --port 8080       pick the port (otherwise the first free one from 8080)
  --read-only       people can download but not upload
  --drop            people can upload but cannot see what is in the folder
  --stop-after 1h   stop sharing by itself after this long (like 30m or 2h)
  --limit 5MB       keep the whole share under this speed per second (like 500KB or 5MB)
```

Texts that visitors send are printed in the terminal.

## If something's not working

- **The other device can't connect.** Make sure both are on the same Wi-Fi (not a guest network) and that Ferry is allowed through the firewall. On Windows that's Settings > Privacy & security > Windows Security > Firewall > Allow an app through firewall.
- **Website mode says "The website is not running".** Start the site on your computer first, double check the port, then reload.
- **The anywhere link never shows up.** It needs a working internet connection and can take up to 45 seconds. Some school and work networks block it.
- **Sharing stops when the computer goes to sleep.** Keep it awake while you're sharing.

## Building it yourself

You'll need [Go](https://go.dev/dl/) 1.24 or newer.

```
go run .                     run the app
go test ./...                run the tests
scripts/build.sh             build everything into dist/
```

The Mac app only comes out universal and signed when `scripts/build.sh mac` runs on a Mac.

To release a new version I change the number in `VERSION` and rewrite `RELEASE_NOTES.md`. Once that's merged into main, GitHub tags it, builds Windows, Mac and Linux, and publishes the release. Pushing a tag like `v0.7.0` by hand still works too.

## License

MIT
