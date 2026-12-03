## What's new in Ferry 0.4.0

This version is about being safe and steady.

- **Updates are checked before they are installed.** Each release now comes with checksums, and Ferry throws away a download that does not match instead of installing it.
- **Get back files that receive mode moved aside.** The Receive page lists files it replaced or removed, with a **Restore** button. They are cleared out after 30 days unless you choose to keep them.
- **Rename, delete and make folders on your computer's side** of the Transfer files page. Deleting moves things to the Recycle Bin or Trash.
- **Speed limit** for sharing, so it does not slow down the internet for others at home.
- **Open Ferry when you sign in**, a new choice in Settings.
- **Copy details for a problem report** in Settings > About. Ferry now keeps a small log to help with this.
- **Fix:** uploading to some FTP over TLS and FTPS servers failed with "connection reset by peer". Ferry found this through new tests against a real FTPS server.
- Easier to use with the keyboard and screen readers: arrow keys in the file lists, clearer field borders, and messages read out.

---

**Windows:** download `ferry-windows-x64.exe` and double-click it.
**Mac:** download `ferry-mac.dmg`, open it, and drag Ferry onto the Applications folder.

The first time you open it your computer will warn you because the app is not from a paid developer account. See the README for the one-time steps.
