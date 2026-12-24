#!/usr/bin/env bash
#
# Sets up ytui and everything it needs. Safe to run again: that updates ytui.
#
#   ./install.sh               install or update
#   ./install.sh --check       only report what is installed
#   ./install.sh --uninstall   remove ytui
#   ./install.sh --help        all options

set -euo pipefail

REPO_URL="https://github.com/ab-e1/ytui"
BIN_DIR="${HOME}/.local/bin"
MIN_MPV="0.36.0"      # plays video inside the terminal
YTDLP_MAX_AGE=90      # days; YouTube breaks old versions
ASSUME_YES=false
ACTION=install
WORK=""

usage() {
  cat <<EOF
Usage: install.sh [options]

Installs ytui to ~/.local/bin, along with mpv, yt-dlp and Deno if they are
missing. Shows what it will do and asks first.

Options:
  -y, --yes          don't ask for confirmation
  --prefix DIR       install to DIR/bin instead of ~/.local/bin
  --check            report what is installed and what is missing, change nothing
  --uninstall        remove ytui
  -h, --help         show this help
EOF
}

# --- Output ------------------------------------------------------------------

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  BOLD=$'\e[1m' RED=$'\e[31m' GREEN=$'\e[32m' YELLOW=$'\e[33m' RESET=$'\e[0m'
else
  BOLD="" RED="" GREEN="" YELLOW="" RESET=""
fi

step() { printf '\n%s==> %s%s\n' "$BOLD" "$*" "$RESET"; }
ok()   { printf '  %s✓%s %s\n' "$GREEN" "$RESET" "$*"; }
warn() { printf '  %s!%s %s\n' "$YELLOW" "$RESET" "$*"; }
bad()  { printf '  %s✗%s %s\n' "$RED" "$RESET" "$*"; }
die()  { printf '%sError:%s %s\n' "$RED" "$RESET" "$*" >&2; exit 1; }

# --- Helpers -----------------------------------------------------------------

have() { command -v "$1" >/dev/null 2>&1; }

cleanup() { if [ -n "$WORK" ]; then rm -rf "$WORK"; fi; }

# at_least VERSION MINIMUM compares dotted versions.
at_least() {
  awk -v a="$1" -v b="$2" 'BEGIN {
    n = split(a, x, "."); m = split(b, y, ".")
    for (i = 1; i <= (n > m ? n : m); i++) {
      if (x[i] + 0 > y[i] + 0) exit 0
      if (x[i] + 0 < y[i] + 0) exit 1
    }
  }'
}

download() { curl --proto '=https' -fsSL --retry 3 -o "$2" "$1" || die "could not download $1"; }

# verify FILE SHA256 refuses a damaged download.
verify() {
  local actual
  if have sha256sum; then
    actual=$(sha256sum "$1" | cut -d' ' -f1)
  else
    actual=$(shasum -a 256 "$1" | cut -d' ' -f1)
  fi
  if [ -z "$2" ] || [ "$actual" != "$2" ]; then
    die "$(basename "$1") is damaged: its checksum doesn't match"
  fi
}

confirm() {
  if $ASSUME_YES; then return 0; fi
  # When piped from curl, stdin is this script, so ask the terminal itself.
  if ! { : </dev/tty; } 2>/dev/null; then
    die "can't ask for confirmation without a terminal. Run again with --yes."
  fi
  local answer
  printf '\n%s [Y/n] ' "$1" >/dev/tty
  read -r answer </dev/tty || answer=n
  case "$answer" in "" | [yY] | [yY][eE][sS]) return 0 ;; *) return 1 ;; esac
}

package_manager() {
  local pm
  for pm in brew apt-get dnf pacman zypper apk; do
    if have "$pm"; then echo "$pm"; return; fi
  done
}

as_root() {
  if [ "$(id -u)" -eq 0 ]; then
    "$@"
  elif have sudo; then
    sudo "$@"
  else
    die "administrator rights are needed, but sudo is missing. Run as root: $*"
  fi
}

install_packages() {
  case "$PM" in
    brew)    brew install "$@" ;;
    apt-get) as_root apt-get update -qq && as_root env DEBIAN_FRONTEND=noninteractive apt-get install -y "$@" ;;
    dnf)     as_root dnf install -y "$@" ;;
    pacman)  as_root pacman -S --needed --noconfirm "$@" ;;
    zypper)  as_root zypper --non-interactive install "$@" ;;
    apk)     as_root apk add "$@" ;;
    *)       die "no supported package manager found. Install these yourself, then run this again: $*" ;;
  esac
}

# --- Versions ----------------------------------------------------------------

mpv_version() { mpv --version 2>/dev/null | sed -n '1s/^mpv v\{0,1\}\([0-9][0-9.]*\).*/\1/p'; }
go_version()  { GOTOOLCHAIN=local go version 2>/dev/null | sed -n 's/.*go\([0-9][0-9.]*\).*/\1/p'; }

# ytdlp_age prints how many days old yt-dlp is; its version is its date.
ytdlp_age() {
  yt-dlp --version 2>/dev/null | awk -F. -v today="$(date -u +%Y.%m.%d)" '
    function days(y, m, d) { if (m < 3) { y--; m += 12 }
      return 365*y + int(y/4) - int(y/100) + int(y/400) + int((153*(m-3)+2)/5) + d }
    NR == 1 && NF >= 3 { split(today, t, "."); print days(t[1]+0, t[2]+0, t[3]+0) - days($1+0, $2+0, $3+0) }'
}

ytdlp_outdated() { local age; age=$(ytdlp_age); [ -z "$age" ] || [ "$age" -gt "$YTDLP_MAX_AGE" ]; }

# --- Check -------------------------------------------------------------------

in_path() { case ":$PATH:" in *":$1:"*) return 0 ;; *) return 1 ;; esac; }

check() {
  local missing=0 version

  step "Checking your setup"
  if have ytui; then
    ok "ytui: $(command -v ytui)"
  elif [ -x "$BIN_DIR/ytui" ]; then
    ok "ytui: $BIN_DIR/ytui"
  else
    bad "ytui is not installed"; missing=1
  fi

  if have yt-dlp; then
    version=$(yt-dlp --version 2>/dev/null || true)
    if ytdlp_outdated; then
      warn "yt-dlp ${version:-(unknown version)} is old. If searches or videos fail, update it."
    else
      ok "yt-dlp $version"
    fi
  else
    bad "yt-dlp is missing (needed to search and play)"; missing=1
  fi

  if have mpv; then
    version=$(mpv_version)
    if [ -z "$version" ] || at_least "$version" "$MIN_MPV"; then
      ok "mpv ${version:-(development version)}"
    else
      warn "mpv $version works, but playing inside the terminal (v) needs $MIN_MPV or newer"
    fi
  else
    bad "mpv is missing (needed to play videos)"; missing=1
  fi

  if have deno; then
    ok "Deno: $(command -v deno)"
  else
    warn "Deno is missing. yt-dlp needs it for some YouTube videos."
  fi

  case "${TERM:-}:${TERM_PROGRAM:-}:${TMUX:+tmux}" in
    *:tmux) warn "tmux shows thumbnails as blocks. See the README to get real images." ;;
    *kitty* | *ghostty*) ok "This terminal shows real images" ;;
    *) ok "This terminal shows thumbnails as blocks (Kitty and Ghostty show real images)" ;;
  esac
  return "$missing"
}

# --- Install -----------------------------------------------------------------

# release_arch prints "x86_64" or "aarch64" where official Linux builds of
# yt-dlp and Deno run: on those processors, with glibc.
release_arch() {
  [ "$(uname -s)" = Linux ] || return 0
  if [ "$PM" = apk ]; then return 0; fi
  case "$(uname -m)" in
    x86_64 | amd64) echo x86_64 ;;
    aarch64 | arm64) echo aarch64 ;;
  esac
}

install_ytdlp_release() {
  local base="https://github.com/yt-dlp/yt-dlp/releases/latest/download" name=yt-dlp_linux
  if [ "$ARCH" = aarch64 ]; then name=yt-dlp_linux_aarch64; fi
  download "$base/$name" "$WORK/$name"
  download "$base/SHA2-256SUMS" "$WORK/yt-dlp.sums"
  verify "$WORK/$name" "$(awk -v n="$name" '$2 == n { print $1 }' "$WORK/yt-dlp.sums")"
  install -m 755 "$WORK/$name" "$BIN_DIR/yt-dlp"
}

install_deno_release() {
  local name="deno-$ARCH-unknown-linux-gnu.zip"
  local base="https://github.com/denoland/deno/releases/latest/download"
  download "$base/$name" "$WORK/$name"
  download "$base/$name.sha256sum" "$WORK/deno.sum"
  verify "$WORK/$name" "$(awk '{ print $1; exit }' "$WORK/deno.sum")"
  unzip -qo "$WORK/$name" -d "$WORK"
  install -m 755 "$WORK/deno" "$BIN_DIR/deno"
}

# temporary_go fetches Go just for this build, leaving the system alone.
temporary_go() {
  local version=$1 os arch file
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) die "please install Go $version or newer, then run this again" ;;
  esac
  file="go$version.$os-$arch.tar.gz"
  download "https://dl.google.com/go/$file" "$WORK/$file"
  download "https://dl.google.com/go/$file.sha256" "$WORK/go.sum"
  verify "$WORK/$file" "$(cut -c1-64 "$WORK/go.sum")"
  tar -xzf "$WORK/$file" -C "$WORK"
  export PATH="$WORK/go/bin:$PATH" GOROOT="$WORK/go"
  export GOPATH="$WORK/gopath" GOCACHE="$WORK/gocache" GOFLAGS=-modcacherw
}

# source_dir prints the checkout this script is part of, if it is.
source_dir() {
  local script="${BASH_SOURCE[0]:-}" dir
  if [ -z "$script" ] || [ ! -f "$script" ]; then return 0; fi
  dir=$(cd "$(dirname "$script")" && pwd)
  if grep -qx 'module ytui' "$dir/go.mod" 2>/dev/null; then echo "$dir"; fi
}

build() {
  local src=$1 wanted current=""
  if [ -z "$src" ]; then
    src="$WORK/src"
    git clone -q --depth 1 "$REPO_URL" "$src"
  fi
  wanted=$(awk '$1 == "go" { print $2; exit }' "$src/go.mod")
  if have go; then current=$(go_version); fi
  # Go 1.21 and later fetch the version they need by themselves.
  if [ -z "$current" ] || ! at_least "$current" 1.21; then
    echo "  Getting Go $wanted for the build (removed afterwards)..."
    temporary_go "$wanted"
  fi
  echo "  Building..."
  (cd "$src" && GOTOOLCHAIN=auto go build -buildvcs=false -trimpath -ldflags "-s -w" -o "$WORK/ytui" .)
  install -m 755 "$WORK/ytui" "$BIN_DIR/ytui"
}

path_help() {
  local line="export PATH=\"$BIN_DIR:\$PATH\"" file
  case "$(basename "${SHELL:-sh}")" in
    fish) line="fish_add_path $BIN_DIR"; file="\$HOME/.config/fish/config.fish" ;;
    zsh)  file="\$HOME/.zshrc" ;;
    bash) file="\$HOME/.bashrc" ;;
    *)    file="your shell's startup file" ;;
  esac
  warn "$BIN_DIR is not in your PATH, so your shell won't find ytui yet."
  echo "    Add this line to $file, then open a new terminal:"
  echo
  echo "      $line"
}

install_all() {
  local src packages=() ytdlp="" deno=""
  local path_was_set=true
  PM=$(package_manager)
  ARCH=$(release_arch)
  src=$(source_dir)
  if ! in_path "$BIN_DIR"; then
    path_was_set=false
    export PATH="$BIN_DIR:$PATH" # to find what an earlier run installed
  fi

  have curl || packages+=(curl)
  have mpv || packages+=(mpv)
  have tar || packages+=(tar)
  if [ -z "$src" ]; then have git || packages+=(git); fi

  # Debian and Ubuntu ship versions of yt-dlp that are too old for YouTube.
  if ! have yt-dlp; then
    if [ "$PM" = apt-get ] && [ -n "$ARCH" ]; then ytdlp=release; else packages+=(yt-dlp); fi
  elif ytdlp_outdated; then
    case "$PM" in
      brew) packages+=(yt-dlp) ;; # this upgrades it
      pacman | apk) ;;            # updated with the rest of the system
      *) if [ -n "$ARCH" ]; then ytdlp=release; fi ;;
    esac
  fi
  if ! have deno; then
    case "$PM" in
      brew | pacman | apk) packages+=(deno) ;;
      *) if [ -n "$ARCH" ]; then
           deno=release
           have unzip || packages+=(unzip)
         fi ;;
    esac
  fi

  step "This will:"
  if [ ${#packages[@]} -gt 0 ]; then echo "  - install with ${PM:-your package manager}: ${packages[*]}"; fi
  if [ "$ytdlp" = release ]; then echo "  - put the latest yt-dlp in $BIN_DIR"; fi
  if [ "$deno" = release ]; then echo "  - put Deno, which yt-dlp needs for YouTube, in $BIN_DIR"; fi
  echo "  - build ytui from ${src:-$REPO_URL} and put it in $BIN_DIR"
  confirm "Continue?" || die "nothing was changed"

  WORK=$(mktemp -d)
  trap cleanup EXIT
  mkdir -p "$BIN_DIR"

  if [ ${#packages[@]} -gt 0 ]; then
    step "Installing packages"
    install_packages "${packages[@]}"
  fi
  if [ "$ytdlp" = release ]; then
    step "Installing yt-dlp"
    install_ytdlp_release
  fi
  if [ "$deno" = release ]; then
    step "Installing Deno"
    # Most things work without it, so a failure here isn't the end.
    (install_deno_release) || warn "Deno could not be installed. Some videos may not play."
  fi
  step "Installing ytui"
  build "$src"
  hash -r

  if check; then
    step "Done"
  else
    die "something is still missing, see above"
  fi
  if ! $path_was_set; then path_help; fi
  if [ "$(command -v ytui)" != "$BIN_DIR/ytui" ]; then
    warn "Another ytui comes first in your PATH: $(command -v ytui)"
  fi
  echo
  echo "  Start it with:  ytui \"your search\""
  echo "  Press ? inside ytui to see all keys."
}

uninstall() {
  [ -e "$BIN_DIR/ytui" ] || die "ytui is not installed in $BIN_DIR"
  confirm "Remove $BIN_DIR/ytui?" || die "nothing was changed"
  rm "$BIN_DIR/ytui"
  ok "Removed ytui. mpv, yt-dlp and Deno were left in place."
  local history="${XDG_STATE_HOME:-$HOME/.local/state}/ytui"
  if [ -e "$history" ]; then echo "  Your search and watch history is still in $history"; fi
}

# Everything runs from here, so a download that was cut short does nothing.
main() {
  while [ $# -gt 0 ]; do
    case "$1" in
      -y | --yes) ASSUME_YES=true ;;
      --prefix)
        [ $# -ge 2 ] || die "--prefix needs a directory"
        case "$2" in /*) BIN_DIR="${2%/}/bin" ;; *) BIN_DIR="$PWD/${2%/}/bin" ;; esac
        shift ;;
      --check) ACTION=check ;;
      --uninstall) ACTION=uninstall ;;
      -h | --help) usage; exit 0 ;;
      *) usage >&2; die "unknown option: $1" ;;
    esac
    shift
  done
  case "$ACTION" in
    install) install_all ;;
    check) check ;;
    uninstall) uninstall ;;
  esac
}

main "$@"
