#!/bin/sh
# Builds Gradium's Phonon runtime (github.com/gradium-ai/xn-ptts, MIT OR Apache-2.0) as
# libptts_ffi.so for arm64 phones and the x86_64 emulator, into app/src/main/jniLibs, which git
# ignores. Without it the app still builds and speaks with the system's TextToSpeech. CI
# (.github/workflows/android.yml) builds it with this script too.
#
# The xn-ptts commit and the NDK, Rust and cargo-ndk versions are pinned in ../phonon.properties.
# Needs rustup, cargo-ndk (`cargo install cargo-ndk --version <cargoNdkVersion> --locked`) and the
# NDK (`sdkmanager "ndk;<ndkVersion>"`), taken from ANDROID_NDK_HOME when it is set, else from
# the SDK in ANDROID_HOME or in local.properties' sdk.dir. PHONON_SRC sets where xn-ptts is checked
# out (build/xn-ptts by default).
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
pin() {
  value=$(sed -n "s/^$1=//p" "$here/phonon.properties")
  [ -n "$value" ] || { echo "phonon.sh: no $1 in phonon.properties" >&2; exit 1; }
  echo "$value"
}
COMMIT=$(pin xnPttsCommit)
NDK_VERSION=$(pin ndkVersion)
RUSTUP_TOOLCHAIN=$(pin rustToolchain)
CARGO_NDK_VERSION=$(pin cargoNdkVersion)
export RUSTUP_TOOLCHAIN
work=${PHONON_SRC:-"$here/build/xn-ptts"}

if [ -z "${ANDROID_NDK_HOME:-}" ]; then
  sdk=${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}
  if [ -z "$sdk" ] && [ -f "$here/local.properties" ]; then
    sdk=$(sed -n 's/^sdk\.dir=//p' "$here/local.properties")
  fi
  ANDROID_NDK_HOME="$sdk/ndk/$NDK_VERSION"
fi
if [ ! -d "$ANDROID_NDK_HOME" ]; then
  echo "phonon.sh: no NDK at $ANDROID_NDK_HOME; install it with sdkmanager \"ndk;$NDK_VERSION\"" >&2
  exit 1
fi
export ANDROID_NDK_HOME

if ! command -v cargo-ndk >/dev/null 2>&1; then
  echo "phonon.sh: cargo-ndk is missing; cargo install cargo-ndk --version $CARGO_NDK_VERSION --locked" >&2
  exit 1
fi

rustup toolchain install "$RUSTUP_TOOLCHAIN" --profile minimal \
  --target aarch64-linux-android --target x86_64-linux-android
have=$(cargo ndk --version 2>/dev/null | sed -n 's/^cargo-ndk //p')
if [ "$have" != "$CARGO_NDK_VERSION" ]; then
  echo "phonon.sh: warning: cargo-ndk ${have:-of unknown version}, the pinned one is $CARGO_NDK_VERSION" >&2
fi

if [ ! -d "$work/.git" ]; then
  git init --quiet "$work"
  git -C "$work" remote add origin https://github.com/gradium-ai/xn-ptts
fi
if ! git -C "$work" cat-file -e "$COMMIT^{commit}" 2>/dev/null; then
  git -C "$work" fetch --quiet --depth 1 origin "$COMMIT"
fi
git -C "$work" checkout --quiet --detach "$COMMIT"
"$work/android/build.sh"
rm -rf "$here/app/src/main/jniLibs"
cp -R "$work/android/jniLibs" "$here/app/src/main/jniLibs"
du -sh "$here"/app/src/main/jniLibs/*/libptts_ffi.so
