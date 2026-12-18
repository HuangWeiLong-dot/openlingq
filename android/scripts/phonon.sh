#!/bin/sh
# Builds Gradium's Phonon runtime (github.com/gradium-ai/xn-ptts, MIT OR Apache-2.0) as
# libptts_ffi.so for arm64 phones and the x86_64 emulator, into app/src/main/jniLibs, which git
# ignores. Without it the app still builds and speaks with the system's TextToSpeech.
#
# Needs Rust (rustup), cargo-ndk (`cargo install cargo-ndk`) and the Android NDK:
#   ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version> scripts/phonon.sh
# Pinned to the commit speech/PhononTTS.kt was copied from; change both together.
set -eu
COMMIT=a7446b1fb7e753482cb048750c2850ce2244f322
here=$(cd "$(dirname "$0")/.." && pwd)
work=${PHONON_SRC:-"$here/build/xn-ptts"}

if [ ! -d "$work/.git" ]; then
  git clone --quiet https://github.com/gradium-ai/xn-ptts "$work"
fi
git -C "$work" fetch --quiet origin "$COMMIT" 2>/dev/null || true
git -C "$work" checkout --quiet "$COMMIT"
"$work/android/build.sh"
rm -rf "$here/app/src/main/jniLibs"
cp -R "$work/android/jniLibs" "$here/app/src/main/jniLibs"
du -sh "$here"/app/src/main/jniLibs/*/libptts_ffi.so
