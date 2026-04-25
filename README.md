# 🛠️ My Scripts Collection

> Scripts I use daily to make my routines easier and automate my workflow.

This is a collection of both homemade scripts and heavily modified open-source scripts from the Linux community. Most of them are designed for Linux environments (specifically tailored and tested on Arch Linux / Hyprland), written in Bash, Go and some other lenguages.

If you find any of these useful, feel free to use them! It's completely ***free*** and ***open source***. 

⭐ **Don't forget to drop a star if you like it to show some support!** ⭐

---

## 📦 What's inside?

Mainly, it's a Go binary named `sync-bins`, when it's executed it creates symblinks of *~/.local/src* files to *~/.local/bin*. 
For scripts of compiled lenguages you should compile the source file and if the binary is in *~/.local/src* the Go binary will link it for you.

---

## ⚙️ Prerequisites

Before installing, make sure you have the following in your system:
* A Linux-based OS.
* `base-devel` / `make` (For compiling standard packages or other compiler for your source code).
* `go` (Only needed if you plan to compile the Golang scripts like `scratch-file`).

---

## 🚀 Installation & Usage

I personally keep my system clean by storing the source code in `~/.local/src/` and creating symlinks to `~/.local/bin/`. You can easily replicate this workflow.

**0. `OPTIONAL`: It's recommended add your `~/.local/bin` to the PATH:**
```bash
# Copy this in your .zshrc / .bashrc or the source file of your Shell
export PATH="$HOME/.local/bin:$PATH"
```

**1. Clone the repository into your source folder:**
```bash
mkdir -p ~/.local/src
git clone [https://github.com/rodrigo-castilla/My-Scripts.git](https://github.com/rodrigo-castilla/My-Scripts.git) ~/.local/src/myscripts
```

**2. Execute Go binary `sync-bins`:**
```bash
cp ~/.local/src/myscripts/sync-bins ~/.local/bin

# Use the following if you did not make the 0 step
# =================================
cd ~/.local/bin

./sync-bins
# =================================

# Use this instead if you executed the 0 step
# =================================
sync-bins
# =================================
```

