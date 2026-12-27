<p align="center">
  <img src="assets/banner.png" alt="Disc '83: the machine's gold frame, red glass, three discs and two ladders" width="100%">
</p>

<p align="center">
  <b>A German wall machine of 1983, rebuilt with play money.</b><br>
  Three discs, two risk ladders and a ring of lights. Three suns bring special games.<br>
  Then a note climbs, and you take what you have or risk it once more.
</p>

<p align="center">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-e8b04a">
  <img alt="Ebitengine 2.10" src="https://img.shields.io/badge/Ebitengine-2.10-8c0f16">
  <img alt="macOS and Linux" src="https://img.shields.io/badge/macOS%20%7C%20Linux-ready%20to%20run-d8431c">
  <img alt="No image or audio files in the game" src="https://img.shields.io/badge/Image%20%26%20audio%20files-none-1f7a42">
  <img alt="License GPL-2.0-or-later" src="https://img.shields.io/badge/License-GPL--2.0--or--later-6b6a66">
</p>

---

## On the wall

<p align="center">
  <img src="assets/risk.png" alt="Take it or risk it: 1.60 DM and 2 special games light up on the right ladder" width="100%">
</p>

<p align="center">
  <img src="assets/suns.png" alt="Three suns: the lights climb the left ladder to draw the special games" width="49%">
  <img src="assets/honey.png" alt="Three suns with two DISC signs: a light runs round the ring in the middle" width="49%">
  <img src="assets/series.png" alt="In a series of 13 special games, the middle disc still turns" width="49%">
  <img src="assets/rules-ladder.png" alt="The rules in the menu, open at: When a ladder lights up" width="49%">
</p>

<p align="center">
  <sub>Taken by <code>tools/shot</code>, which draws the real game without a window.</sub>
</p>

## Features

- 🎰 **The rules of the original.** The three discs carry its symbols in its order. The left disc turns once more if you
  like, wins climb a ladder if you press while the light is right, and half of a big win can be put aside.
- 🎵 **Its notes.** Every step of the ladder has its own pair of tones, and they rise with the money. They were
  measured on recordings of two real machines, as were the tunes for a draw, a win taken and a win lost. Reach 50
  special games and it plays the "Ode to Joy", as the real one does.
- ⏱️ **Its pace.** A game takes 15 seconds, as the law then asked. **Quick** in the settings shortens the wait.
- 💡 **Lamps, drums and coins.** Lamps warm up and fade, the counter of special games rolls, the credit clunks
  up ten pfennigs at a time.
- 📖 **All the rules in English** in the menu, with the German words of the front translated. The front stays as it was.
- 👋 **Playable without reading.** A card says what is happening, what you can do now, and with which key.
- 🪙 **Play money only.** You come in with 20 DM. When it is gone, you fetch more. The purse shows honestly how
  far down you are.
- 🎮 **Every key can be changed**, and everything works with the mouse.

## Download

Get the file for your computer from the [latest release](https://github.com/vanvonvan/disc83/releases/latest).
There is nothing else to install.

| Computer | File |
|---|---|
| Mac, Apple Silicon or Intel, macOS 13 or newer | `Disc83-…-macos.zip` |
| Linux, most PCs | `Disc83-…-linux-x86_64.tar.gz` |
| Linux on ARM | `Disc83-…-linux-arm64.tar.gz` |

**On a Mac**

1. Double-click the zip, and drag **Disc83** to your Applications folder.
2. Open it. The first time, macOS says it can't check the app, because it isn't registered with Apple.
   Click **Done**.
3. Open **System Settings → Privacy & Security**, scroll down, and click **Open Anyway** next to Disc83.
   You only do this once.

**On Linux**

```sh
tar xzf Disc83-*-linux-*.tar.gz
cd Disc83-*-linux-*/
./disc83
```

Disc '83 needs a desktop with OpenGL. Without working sound it plays silently.

## Build it yourself

You need [Go](https://go.dev/dl) 1.27 or newer. On Linux, also the
[packages Ebitengine needs](https://ebitengine.org/en/documents/install.html).

```sh
git clone https://github.com/vanvonvan/disc83.git
cd disc83
make run        # play it
make install    # on a Mac: put it in Applications
```

## How to play

| Key | Mouse | |
|---|---|---|
| `1` `2` `3` `4` | a coin | insert 10 Pf, 1 DM, 2 DM or 5 DM |
| `Space` or `S` | Start | start; turn the left disc again |
| `A` / `G` | Risiko | while the next step is lit: climb the left / right ladder; while 00 is lit: lose the win |
| `F` | right Stop | take the win; stop the right disc |
| `D` | middle Stop | put half of 5 or more special games aside; stop the middle disc |
| `P` | Pay out | get the credit back |
| `Esc` `M` `F11` | Menu | menu, sound, full screen |

- **Three equal amounts** win that amount, in the upper or lower windows. The sun in the middle stands for any amount.
- **0.30 and 0.40 DM** start a draw on the yellow part of a ladder.
- **Risk:** the next step and 00 light up in turn. Your press takes the one that is lit, and the card on the left says
  how many seconds early or late it was. The higher you are, the shorter the step is lit
  (0.27 s at first, 0.08 s at the top) and the longer the 00. It always lights up with the higher note.
- **Three suns** draw special games: on the right ladder, on the left with one DISC sign below, in the ring with two.
- **Each disc has its own Stop**, and it stands half a second after you press. Press early and it is remembered.
- **In a special game** a striped field in the middle pays 3 DM.
- **Start or Risiko while only the middle disc turns** switches that button's automatic on or off. The Start automatic
  turns the left disc again unless it shows a sun; the Risiko automatic gambles money up to 2 or 3 special games.

## What is true, and what is a guess

The rules come from collectors' descriptions of the machine. The discs come from a recording of one
machine; notes and times also from a recording of a second one, which plays the same pitches a little slower.
Three things could not be read or heard there, and are guesses:

- the chances in the draws on the two ladders (those in the ring are printed on the glass),
- the notes when you risk 50 special games for 100, or 40 for 90: no recording shows it,
- the exact chance of each stop of a disc: here every stop is equally likely.

One thing is different on purpose: here the light that is lit when you press Risiko decides. In the recording it
doesn't seem to, as presses on the same note won and lost, and a patent of the maker from 1984 lets a random generator
decide. The notes keep the even beat of the recordings on every step. The Risiko-Automatik still has an even chance.

If you never risk, or leave it to the automatic, the machine gives back about 88 to 93 of every 100 DM. If you always
risk without looking, you get back very little; if you hit the light every time, over 400. `make payback` plays 60,000
games in each of six ways to work it out. Where a disc stops is luck, never timing.

## How it works

**The machine** (`internal/machine`) is a clockwork of phases that moves 60 times a second and knows nothing of the
screen. It says what happens; the picture and the sound follow.

**The front** (`internal/ui`) is painted in code, once for each window size: brushed gold, red glass, lettering, discs. A
frame then only turns the discs and lights the lamps.

**The sound** (`internal/sound`) is a small synthesiser: a square wave through a tiny speaker for the notes, ringing
metal for coins and counters, and the hum of the motor.

Disc '83 doesn't use the network. Its settings, purse and machine are one JSON file.

## Development

```sh
make test         # the rules, the payback, the notes, saving and the screens
make e2e          # start the finished game, play it with keys, and measure the notes it makes
make check        # formatting, vet, and the tests with the race detector
make payback      # what the machine gives back
make dist         # make the downloads for a release (on macOS)
make screenshot   # take the README's pictures again
make art          # paint the icon, banner and social preview
```

The tests never touch your purse. Set `DISC83_DATA` to a folder to make the game keep its file there.

## Project layout

```
main.go              starts the game
internal/machine     the rules: discs, ladders, draws, special games, coins
internal/sound       the synthesiser and the measured notes
internal/speaker     sends the sound to the speakers, and stays quiet without them
internal/store       settings, controls, the purse and the machine
internal/ui          the front, the cards, menus, controls, and the banner
tools/               screenshots and art, and the end-to-end test
packaging/           scripts that make the Mac app and the downloads
assets/              README art and the app icon
```

## License

GPL-2.0-or-later. See [LICENSE](LICENSE). The fonts Bowlby One, Antonio and Archivo are under the SIL Open Font
License, included in `internal/ui/fonts`.

This is a private hobby project. It has no connection to the maker of the original machine, whose names and signs
belong to it.
